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
	"[output truncated: only the last %d lines / at most %dKB were kept. For the full content, rerun with a narrower command, or page through it with head, tail, or sed -n.]",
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
