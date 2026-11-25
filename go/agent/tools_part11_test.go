package agent

import (
	"context"
	"reassay/llm"
	"strings"
	"testing"
)

func _raf1247a64All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf1247a64Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunOneUnknownTool(t *testing.T) {
	r := &Runner{Exec: &fakeExec{}, Tools: &fakeToolbox{}}
	res := r.runOne(context.Background(), llm.ToolCall{Name: "wat", Arguments: `{}`})
	if !strings.Contains(res.Output, "unknown tool: wat") {
		t.Fatalf("output = %q", res.Output)
	}
}
func TestRunOneWithoutToolbox(t *testing.T) {
	r := &Runner{Exec: &fakeExec{}}
	for _, name := range []string{"read", "write", "edit", "todo"} {
		res := r.runOne(context.Background(), llm.ToolCall{Name: name, Arguments: `{}`})
		if !strings.Contains(res.Output, "unknown tool: "+name) {
			t.Errorf("%s: %q", name, res.Output)
		}
	}
}
