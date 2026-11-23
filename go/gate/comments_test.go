package gate

import (
	"fmt"
	"strings"
	"testing"

	"reassay/commentlint"
)

func Test11NoComments(t *testing.T) {
	root := repoRoot(t)
	findings, err := commentlint.Scan(root)
	if err != nil {
		t.Fatalf("注释扫描失败: %v", err)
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
		fmt.Fprintf(&report, "另有 %d 处未列出\n", len(findings)-limit)
	}
	t.Fatalf("注释检查失败：%d 处\n%s\n"+
		"怎么修：删除这些注释（包括行尾注释与块注释），只保留 //go:build、//go:embed 编译指令与 .ps1 首行 shebang；"+
		"行为说明移到 core/ 文档，可执行契约写进测试。",
		len(findings), report.String())
}
