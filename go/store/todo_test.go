package store

import "testing"

func TestRenderTodo(t *testing.T) {
	got := RenderTodo([]TodoItem{
		{Content: "write main.go", Status: "pending"},
		{Content: "run tests", Status: "in_progress"},
		{Content: "edit README", Status: "done"},
	})
	want := "  ☐ write main.go\n  ▸ run tests\n  ☑ edit README\n"
	if got != want {
		t.Fatalf("RenderTodo = %q, want %q", got, want)
	}
}
