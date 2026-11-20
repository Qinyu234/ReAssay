package main

import (
	"testing"

	"reassay/store"
)

// todo 旁注：标题一行，整块清单缩进两格。
func TestAsideTodo(t *testing.T) {
	ev := store.Event{Type: "todo", Dir: "in", Items: []store.TodoItem{
		{Content: "写 main.go", Status: "pending"},
		{Content: "跑测试", Status: "in_progress"},
	}}
	got, ok := aside(ev, "←")
	if !ok {
		t.Fatal("todo 应当被认成旁注")
	}
	want := "← todo:\n    ☐ 写 main.go\n    ▸ 跑测试\n"
	if got != want {
		t.Fatalf("aside(todo) = %q, want %q", got, want)
	}
}

// notice 旁注：一行抬起。
func TestAsideNotice(t *testing.T) {
	ev := store.Event{Type: "notice", Dir: "out", Content: "世界在会话之后被回退过（链尾 #5 是一次撤销）；不要假定上次改动还在。"}
	got, ok := aside(ev, "→")
	if !ok {
		t.Fatal("notice 应当被认成旁注")
	}
	want := "→ notice: 世界在会话之后被回退过（链尾 #5 是一次撤销）；不要假定上次改动还在。\n"
	if got != want {
		t.Fatalf("aside(notice) = %q, want %q", got, want)
	}
	if _, ok := aside(store.Event{Type: "message", Role: "user", Content: "问"}, "→"); ok {
		t.Fatal("普通消息不该被当成旁注")
	}
}

// todo / notice 不参与轮数与用量统计：Summarize 只认 assistant。
func TestSummarizeIgnoresAsides(t *testing.T) {
	session := &store.Session{Events: []store.Event{
		{Type: "todo", Items: []store.TodoItem{{Content: "写", Status: "pending"}}},
		{Type: "notice", Content: "世界被回退过"},
		{Type: "message", Role: "assistant", Input: 10, Cached: 2, Output: 5},
	}}
	summary := store.Summarize(session)
	if summary.Turns != 1 || summary.Input != 10 || summary.Output != 5 {
		t.Fatalf("summary = %+v", summary)
	}

	bare := store.Summarize(&store.Session{Events: []store.Event{
		{Type: "todo", Items: []store.TodoItem{{Content: "写", Status: "pending"}}},
		{Type: "notice", Content: "旁注"},
	}})
	if bare.Turns != 0 || bare.Input != 0 || bare.Output != 0 {
		t.Fatalf("只有旁注也被算进了统计：%+v", bare)
	}
}
