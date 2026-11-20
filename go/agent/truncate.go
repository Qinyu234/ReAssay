package agent

// 输出截断：留给模型的只有最后 2000 行 / 50KB（先撞到哪个算哪个）。
//
// 超限时完整内容会溢写到宿主上的一个文件，但那份文件只给人和调试用：
// 它不在挂载点（世界）里，模型的世界坐标里没有它，read 也解析不到。
// 因此给模型的提示只说「截断了、下一步怎么做」，绝不带这个路径——
// 带了既泄漏宿主目录，又只会让模型拿一个读不了的路径反复试。
//
// 数字照 PI 的 bash 工具：DEFAULT_MAX_LINES = 2000，DEFAULT_MAX_BYTES = 50KB。

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

const (
	maxLines = 2000
	maxBytes = 50 * 1024
)

// truncateNote 是截断时附在模型可见文本末尾的说明。
//
// 它必须同时交代两件事：留下了多少（最后 N 行 / 最多 N KB），以及想拿到
// 更多该怎么做（重跑得更精确，或者用 head/tail/sed -n 分段）。数字从常量
// 来，改上限时提示跟着变，不会说一套做一套。
var truncateNote = fmt.Sprintf(
	"[输出被截断：只保留了最后 %d 行 / 最多 %dKB。需要完整内容请用更精确的命令重跑，或用 head、tail、sed -n 分段查看。]",
	maxLines, maxBytes/1024,
)

// truncate 把输出压到上限以内。没超就原样返回。
func truncate(out string) Result {
	if len(out) <= maxBytes && strings.Count(out, "\n") <= maxLines {
		return Result{Output: out}
	}

	path, err := spillFile(out)
	if err != nil {
		// 写不出溢写文件也不能把全部输出塞回去：只留下截断的部分。
		// 路径留空，模型可见的提示本来就不含路径，所以少了文件也照常提示。
		path = ""
	}

	// 先按行取尾部，再按字节取尾部——两个上限都要守。
	lines := strings.Split(out, "\n")
	if len(lines) > maxLines {
		lines = lines[len(lines)-maxLines:]
	}
	tail := strings.Join(lines, "\n")
	for len(tail) > maxBytes {
		tail = tail[len(tail)-maxBytes/2:]
	}

	return Result{Output: tail, Truncated: true, FullPath: path}
}

// spillFile 把完整输出写到宿主上的溢写文件，返回路径。
//
// 这个路径只进 Result.FullPath（人看、调试用），不进任何给模型的文本。
func spillFile(content string) (string, error) {
	dir := spillDir()
	// 0o700：溢写内容可能包含命令输出里的敏感信息，不让同机其他用户读。
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	// 文件名只有固定前缀 + CreateTemp 的随机后缀：不带命令、项目名或
	// 会话信息，光看文件名推不出内容，也不会把世界里的名字带到宿主上。
	f, err := os.CreateTemp(dir, "out-*.log")
	if err != nil {
		return "", err
	}
	defer f.Close()
	if _, err := f.WriteString(content); err != nil {
		return "", err
	}
	return f.Name(), nil
}

// spillDir 是溢写文件的落盘目录，只给人和调试用，模型读不到。
//
// 为什么是用户缓存目录：
//   - 不在挂载点（世界）里，不落链、不进快照，模型列目录时也看不到；
//   - 不放在公共临时目录：那里是所有程序共用的命名空间，同机进程容易
//     猜到或扫到别人的输出；用户缓存目录按用户隔离，适合存这种全文。
//
// 取不到缓存目录的极少数环境退回临时目录下的固定子目录，位置变了，但
// 仍然在世界之外。这个函数失败不了，所以不返回错误。
func spillDir() string {
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		return filepath.Join(base, "reassay", "spill")
	}
	return filepath.Join(os.TempDir(), "reassay-spill")
}
