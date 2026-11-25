package world

import "strings"

func EncodeBlock(lines []string) []byte {
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

func DecodeBlock(bytes []byte) ([]string, error) {
	if len(bytes) == 0 {
		return nil, nil
	}
	text := string(bytes)
	if !utf8Valid(text) {
		return nil, errNotUTF8
	}
	lines := strings.Split(text, "\n")
	tail := lines[len(lines)-1]
	lines = lines[:len(lines)-1]
	if tail != "" {
		return nil, errBlockNewline
	}
	return lines, nil
}
