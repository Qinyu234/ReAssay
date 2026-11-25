package gate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/commentlint"
)

func TestNoCommentsAndNoHanOutsideREADMEZh(t *testing.T) {
	root := repoRoot(t)
	if _, err := os.Stat(filepath.Join(root, "README.md")); err == nil {
		t.Fatalf("duplicate root README.md is not allowed alongside README_zh.md")
	}
	findings, err := commentlint.Scan(root)
	if err != nil {
		t.Fatalf("comment and language scan failed: %v", err)
	}
	if len(findings) == 0 {
		return
	}
	limit := len(findings)
	if limit > 20 {
		limit = 20
	}
	var report strings.Builder
	for _, finding := range findings[:limit] {
		fmt.Fprintf(&report, "%s:%d:%d: %s\n", finding.Path, finding.Line, finding.Column, finding.Text)
	}
	if len(findings) > limit {
		fmt.Fprintf(&report, "and %d more not listed\n", len(findings)-limit)
	}
	t.Fatalf("comment and language check failed: %d findings\n%s\n"+
		"how to fix: remove all comments from source files and remove all Chinese characters outside top-level README_zh.md.",
		len(findings), report.String())
}
