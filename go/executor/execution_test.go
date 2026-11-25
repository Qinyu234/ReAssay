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
		t.Fatalf("create file: %v", err)
	}
	e, err := Open(Config{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	capability, err := e.Capability("s1")
	if err != nil {
		t.Fatalf("get default capability: %v", err)
	}
	call := Call{ID: "call-write", Name: "write", Arguments: `{"path":"a.txt","content":"two\n"}`}
	op, res := e.Execute(context.Background(), capability, "s1", call)
	if op.Denied {
		t.Fatalf("plan was denied: %+v", op)
	}
	if res.ExitCode != 0 {
		t.Fatalf("execution failed: %+v", res)
	}
	if res.Seq == 0 {
		t.Fatalf("write has no chain sequence number: %+v", res)
	}
	content, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(content) != "two\n" {
		t.Fatalf("a.txt = %q", content)
	}
	records, err := e.Chain().Records()
	if err != nil {
		t.Fatalf("read chain: %v", err)
	}
	if len(records) != 1 || records[0].Seq != res.Seq {
		t.Fatalf("chain records = %+v, execution sequence = %d", records, res.Seq)
	}
	if e.World().Root() == "" {
		t.Fatal("World root is empty")
	}
	expected, err := os.Stat(root)
	if err != nil {
		t.Fatalf("stat root: %v", err)
	}
	actual, err := os.Stat(e.World().Root())
	if err != nil {
		t.Fatalf("stat World root: %v", err)
	}
	if !os.SameFile(expected, actual) {
		t.Fatalf("World root = %q, want %q", e.World().Root(), root)
	}
}

func TestExecuteReauthorizesWrite(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "a.txt"), []byte("one\n"), 0o644); err != nil {
		t.Fatalf("create file: %v", err)
	}
	e, err := Open(Config{Root: root})
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	call := Call{ID: "call-write", Name: "write", Arguments: `{"path":"a.txt","content":"hacked\n"}`}
	op, res := e.Execute(context.Background(), readOnlyCapability(t), "s1", call)
	if !op.Denied {
		t.Fatalf("write under a read-only capability was not denied: %+v", op)
	}
	if res.ExitCode != -1 {
		t.Fatalf("denial exit code = %d", res.ExitCode)
	}
	content, err := os.ReadFile(filepath.Join(root, "a.txt"))
	if err != nil {
		t.Fatalf("read file: %v", err)
	}
	if string(content) != "one\n" {
		t.Fatalf("a.txt was overwritten with %q", content)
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
		t.Fatalf("read directory: %v", err)
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(token.NewFileSet(), name, nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, spec := range file.Imports {
			imp, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				t.Fatalf("parse import in %s: %v", name, err)
			}
			if forbidden[imp] {
				t.Fatalf("%s must not import %s: the executor must not write sessions", name, imp)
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
			t.Fatalf("description or parameters are empty for tool %q", tool.Name)
		}
	}
	for _, want := range []string{"bash", "read", "write", "edit", "todo"} {
		if !names[want] {
			t.Fatalf("tool catalog is missing %q: %v", want, names)
		}
	}
}

func TestDeniedResultIsChineseDenial(t *testing.T) {
	res := deniedResult(Operation{Reason: "irreversible operation has no checkpoint and was denied"})
	if res.ExitCode != -1 {
		t.Fatalf("denial exit code = %d", res.ExitCode)
	}
	if !strings.Contains(res.Output, "permission denied") || !strings.Contains(res.Output, "checkpoint") {
		t.Fatalf("denial output = %q", res.Output)
	}
	if text := FormatResult(res); !strings.Contains(text, "permission denied") {
		t.Fatalf("model text = %q", text)
	}
}
