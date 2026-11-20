package main

import (
	"testing"

	"reassay/store"
)

// 每轮组装请求时，最后一条 todo 要重新注入 System。
func TestWithTodoInjectsLatestList(t *testing.T) {
	session := &store.Session{Events: []store.Event{
		{Type: "todo", Items: []store.TodoItem{{Content: "旧的", Status: "done"}}},
		{Type: "todo", Items: []store.TodoItem{
			{Content: "写 main.go", Status: "pending"},
			{Content: "跑测试", Status: "in_progress"},
		}},
		{Type: "notice", Content: "旁注不该影响清单"},
	}}
	want := "你是助手\n\n当前清单：\n  ☐ 写 main.go\n  ▸ 跑测试\n"
	if got := withTodo("你是助手", session); got != want {
		t.Fatalf("System = %q, want %q", got, want)
	}
}

// 没有 todo 就不动 System。
func TestWithTodoLeavesSystemAlone(t *testing.T) {
	session := &store.Session{Events: []store.Event{{Type: "message", Role: "user", Content: "问"}}}
	if got := withTodo("你是助手", session); got != "你是助手" {
		t.Fatalf("System = %q", got)
	}
	if got := withTodo("", session); got != "" {
		t.Fatalf("System = %q", got)
	}
}
