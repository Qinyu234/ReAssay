package linelint

import (
	"cmp"
	"fmt"
	"go/token"
	"sort"
	"strings"
)

func newFinding(rule, path string, line, column int, message string) Finding {
	return Finding{Rule: rule, Path: path, Line: line, Column: column, Message: message}
}

func newLinesFinding(path string, lines int) Finding {
	message := fmt.Sprintf("file has %d lines; maximum is %d", lines, MaxLines)
	finding := newFinding(RuleFileLines, path, 1, 1, message)
	finding.Lines = lines
	return finding
}

func newGoFinding(rule, path string, pos token.Pos, fset *token.FileSet, message string) Finding {
	position := fset.Position(pos)
	return newFinding(rule, path, position.Line, position.Column, message)
}

func sortFindings(findings []Finding) {
	sort.SliceStable(findings, func(i, j int) bool {
		return cmp.Or(
			strings.Compare(findings[i].Path, findings[j].Path),
			cmp.Compare(findings[i].Line, findings[j].Line),
			cmp.Compare(findings[i].Column, findings[j].Column),
			strings.Compare(findings[i].Rule, findings[j].Rule),
			strings.Compare(findings[i].Message, findings[j].Message),
		) < 0
	})
}

func cycleMessage(prefix string, cycle []string, labels map[string]string) string {
	parts := make([]string, 0, len(cycle))
	for _, id := range cycle {
		label := labels[id]
		if label == "" {
			label = id
		}
		parts = append(parts, label)
	}
	return prefix + ": " + strings.Join(parts, " -> ")
}
