package agent

// 输出截断：留给模型的只有最后 2000 行 / 50KB（先撞到哪个算哪个），
// 完整内容写到一个临时文件，路径告诉模型。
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

// Truncate 把输出压到上限以内。没超就原样返回。
func Truncate(out string) Result {
	if len(out) <= maxBytes && strings.Count(out, "\n") <= maxLines {
		return Result{Output: out}
	}

	path, err := spillFile(out)
	if err != nil {
		// 写不出临时文件也不能把全部输出塞回去：只留下截断的部分，
		// 并说清楚完整内容没存下来。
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

// spillFile 把完整输出写到临时文件，返回路径。
func spillFile(content string) (string, error) {
	dir := filepath.Join(os.TempDir(), "reassay-bash")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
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

// truncationNote 是给人看的一句话（模型看到的是 formatForModel 里的那句）。
func truncationNote(r Result) string {
	if !r.Truncated {
		return ""
	}
	return fmt.Sprintf("截断到 %d 行 / %dKB", maxLines, maxBytes/1024)
}
