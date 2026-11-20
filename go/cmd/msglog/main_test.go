package main

import (
	"bytes"
	"encoding/json"
	"strings"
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

// 导出：第一行是会话头，后面一行一个事件。
func TestWriteJSONL(t *testing.T) {
	session := &store.Session{
		Header: store.Header{
			Type: "session", Version: 1, ID: "s1", Project: "--a--", Cwd: "/a",
			Provider: "p", Model: "m", CreatedAt: 1,
		},
		Events: []store.Event{
			{Seq: 0, Type: "message", Time: 2, Dir: "out", Role: "user", Content: "问"},
			{Seq: 1, Type: "todo", Time: 3, Dir: "in", Items: []store.TodoItem{{Content: "写", Status: "pending"}}},
		},
	}
	var buf bytes.Buffer
	if err := writeJSONL(&buf, session); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("导出 %d 行，want 3：%q", len(lines), buf.String())
	}
	var header store.Header
	if err := json.Unmarshal([]byte(lines[0]), &header); err != nil {
		t.Fatal(err)
	}
	if header.Type != "session" || header.ID != "s1" {
		t.Fatalf("第一行不是会话头：%+v", header)
	}
	var ev store.Event
	if err := json.Unmarshal([]byte(lines[1]), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Seq != 0 || ev.Content != "问" {
		t.Fatalf("事件行不对：%+v", ev)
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
