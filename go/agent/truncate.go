package agent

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

var truncateNote = fmt.Sprintf(
	"[输出被截断：只保留了最后 %d 行 / 最多 %dKB。需要完整内容请用更精确的命令重跑，或用 head、tail、sed -n 分段查看。]",
	maxLines, maxBytes/1024,
)

func truncate(out string) Result {
	if len(out) <= maxBytes && strings.Count(out, "\n") <= maxLines {
		return Result{Output: out}
	}

	path, err := spillFile(out)
	if err != nil {
		path = ""
	}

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

func spillFile(content string) (string, error) {
	dir := spillDir()
	if err := os.MkdirAll(dir, 0o700); err != nil {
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

func spillDir() string {
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		return filepath.Join(base, "reassay", "spill")
	}
	return filepath.Join(os.TempDir(), "reassay-spill")
}
