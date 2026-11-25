package linelint

import (
	"bytes"
	"fmt"
	"unicode/utf8"
)

func textFindings(path string, data []byte) []Finding {
	findings := make([]Finding, 0)
	if lines := countLines(data); lines > MaxLines {
		findings = append(findings, newLinesFinding(path, lines))
	}
	return append(findings, longLineFindings(path, data)...)
}

func longLineFindings(path string, data []byte) []Finding {
	findings := make([]Finding, 0)
	for index, raw := range bytes.Split(data, []byte{'\n'}) {
		line := bytes.TrimSuffix(raw, []byte{'\r'})
		runes := utf8.RuneCount(line)
		if runes <= MaxLineRunes {
			continue
		}
		message := fmt.Sprintf("line has %d runes; maximum is %d", runes, MaxLineRunes)
		findings = append(findings, newFinding(RuleLineLength, path, index+1, 1, message))
	}
	return findings
}

func countLines(data []byte) int {
	if len(data) == 0 {
		return 0
	}
	lines := bytes.Count(data, []byte{'\n'})
	if data[len(data)-1] != '\n' {
		lines++
	}
	return lines
}

func isText(data []byte) bool {
	return utf8.Valid(data) && bytes.IndexByte(data, 0) < 0
}
