package executor

import (
	"context"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestExecuteWritesThroughFilesystem(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatalf("造文件：%v", err)
	}
	e, err := Open(Config{Root: root})
	if err != nil {
		t.Fatalf("Open：%v", err)
	}
	capability, err := e.Capability("s1")
	if err != nil {
		t.Fatalf("取默认能力：%v", err)
	}
	call := Call{ID: "call-write", Name: "write", Arguments: `{"path":"a.txt","content":"two\n"}`}
	op, res := e.Execute(context.Background(), capability, "s1", call)
	if op.Denied {
		t.Fatalf("计划被拒：%+v", op)
	}
	if res.ExitCode != 0 {
		t.Fatalf("执行失败：%+v", res)
	}
	if res.Seq == 0 {
		t.Fatalf("写没有链序号：%+v", res)
	}
	content, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatalf("读文件：%v", err)
	}
	if string(content) != "two\n" {
		t.Fatalf("a.txt = %q", content)
	}
	records, err := e.Chain().Records()
	if err != nil {
		t.Fatalf("读链：%v", err)
	}
	if len(records) != 1 || records[0].Seq != res.Seq {
		t.Fatalf("链记录 = %+v，执行序号 = %d", records, res.Seq)
	}
	if e.World().Root() == "" {
		t.Fatal("World 根为空")
	}
	expected, err := os.Stat(root)
	if err != nil {
		t.Fatalf("取根状态：%v", err)
	}
	actual, err := os.Stat(e.World().Root())
	if err != nil {
		t.Fatalf("取 World 根状态：%v", err)
	}
	if !os.SameFile(expected, actual) {
		t.Fatalf("World 根 = %q，期望 %q", e.World().Root(), root)
	}
}

func TestExecuteReauthorizesWrite(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatalf("造文件：%v", err)
	}
	e, err := Open(Config{Root: root})
	if err != nil {
		t.Fatalf("Open：%v", err)
	}
	call := Call{ID: "call-write", Name: "write", Arguments: `{"path":"a.txt","content":"hacked\n"}`}
	op, res := e.Execute(context.Background(), readOnlyCapability(t), "s1", call)
	if !op.Denied {
		t.Fatalf("只读能力下的写没被拒：%+v", op)
	}
	if res.ExitCode != -1 {
		t.Fatalf("拒绝退出码 = %d", res.ExitCode)
	}
	content, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatalf("读文件：%v", err)
	}
	if string(content) != "one\n" {
		t.Fatalf("a.txt 被改写成 %q", content)
	}
}

func TestExecutorDoesNotWriteSessions(t *testing.T) {
	forbidden := map[string]bool{
		"reassay/store":         true,
		"reassay/modelserver":   true,
		"reassay/mcpserver":     true,
		"reassay/configuration": true,
	}
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("读目录：%v", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("解析 %s：%v", name, err)
		}
		for _, spec := range file.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatalf("解析 import %s：%v", name, err)
			}
			if forbidden[imp] {
				t.Fatalf("%s 不该 import %s：执行器不能写会话", name, imp)
			}
		}
	}
}

func TestToolsCoverAgentCatalog(t *testing.T) {
	e := &Executor{}
	names := map[string]bool{}
	for _, tool := range e.Tools() {
		names[tool.Name] = true
		if tool.Description == "" || len(tool.Parameters) == 0 {
			t.Fatalf("工具 %q 的描述或参数为空", tool.Name)
		}
	}
	for _, want := range []string{"bash", "read", "write", "edit", "todo"} {
		if !names[want] {
			t.Fatalf("工具目录里没有 %q：%v", want, names)
		}
	}
}

func TestDeniedResultIsChineseDenial(t *testing.T) {
	res := deniedResult(Operation{Reason: "不可逆操作没有检查点，已拒绝"})
	if res.ExitCode != -1 {
		t.Fatalf("拒绝退出码 = %d", res.ExitCode)
	}
	if !strings.Contains(res.Output, "权限拒绝") || !strings.Contains(res.Output, "检查点") {
		t.Fatalf("拒绝输出 = %q", res.Output)
	}
	if text := FormatResult(res); !strings.Contains(text, "权限拒绝") {
		t.Fatalf("模型文本 = %q", text)
	}
}
