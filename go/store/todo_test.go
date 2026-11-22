package store

import "testing"

func TestRenderTodo(t *testing.T) {
	got := RenderTodo([]TodoItem{
		{Content: "写 main.go", Status: "pending"},
		{Content: "跑测试", Status: "in_progress"},
		{Content: "改 README", Status: "done"},
	})
	want := "  ☐ 写 main.go\n  ▸ 跑测试\n  ☑ 改 README\n"
	if got != want {
		t.Fatalf("RenderTodo = %q, want %q", got, want)
	}
}
