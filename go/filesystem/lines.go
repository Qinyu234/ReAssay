package filesystem

import (
	"fmt"
	"strings"
)

func numberLines(content string, offset, limit int) (string, int) {
	lines := splitLines(content)
	start := offset - 1
	if start > len(lines) {
		start = len(lines)
	}
	end := start + limit
	if end > len(lines) {
		end = len(lines)
	}
	var b strings.Builder
	given := 0
	for index := start; index < end; index++ {
		line := fmt.Sprintf("%d\t%s\n", index+1, lines[index])
		if b.Len()+len(line)+100 > readMaxBytes {
			break
		}
		b.WriteString(line)
		given++
	}
	if start+given < len(lines) {
		fmt.Fprintf(&b, "… (%d lines total; from line %d only %d lines shown)\n", len(lines), offset, given)
	}
	return b.String(), given
}

func splitLines(content string) []string {
	if content == "" {
		return nil
	}
	lines := strings.Split(content, "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	for index := range lines {
		lines[index] = strings.TrimSuffix(lines[index], "\r")
	}
	return lines
}
