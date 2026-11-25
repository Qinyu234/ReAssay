package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"reassay/store"
)

func TestAsideTodo(t *testing.T) {
	ev := store.Event{Type: "todo", Dir: "in", Items: []store.TodoItem{
		{Content: "write main.go", Status: "pending"},
		{Content: "run tests", Status: "in_progress"},
	}}
	got, ok := aside(ev, "←")
	if !ok {
		t.Fatal("todo should be treated as an aside")
	}
	want := "← todo:\n    ☐ write main.go\n    ▸ run tests\n"
	if got != want {
		t.Fatalf("aside(todo) = %q, want %q", got, want)
	}
}

func TestAsideNotice(t *testing.T) {
	ev := store.Event{Type: "notice", Dir: "out", Content: "the world was rolled back after this session (chain tail #5 is an undo); do not assume the previous change is still there."}
	got, ok := aside(ev, "→")
	if !ok {
		t.Fatal("notice should be treated as an aside")
	}
	want := "→ notice: the world was rolled back after this session (chain tail #5 is an undo); do not assume the previous change is still there.\n"
	if got != want {
		t.Fatalf("aside(notice) = %q, want %q", got, want)
	}
	if _, ok := aside(store.Event{Type: "message", Role: "user", Content: "question"}, "→"); ok {
		t.Fatal("an ordinary message must not be treated as an aside")
	}
}

func TestWriteJSONL(t *testing.T) {
	session := &store.Session{
		Header: store.Header{
			Type: "session", Version: 1, ID: "s1", Project: "--a--", Cwd: "/a",
			Provider: "p", Model: "m", CreatedAt: 1,
		},
		Events: []store.Event{
			{Seq: 0, Type: "message", Time: 2, Dir: "out", Role: "user", Content: "question"},
			{Seq: 1, Type: "todo", Time: 3, Dir: "in", Items: []store.TodoItem{{Content: "write", Status: "pending"}}},
		},
	}
	var buf bytes.Buffer
	if err := writeJSONL(&buf, session); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimRight(buf.String(), "\n"), "\n")
	if len(lines) != 3 {
		t.Fatalf("exported %d lines, want 3: %q", len(lines), buf.String())
	}
	var header store.Header
	if err := json.Unmarshal([]byte(lines[0]), &header); err != nil {
		t.Fatal(err)
	}
	if header.Type != "session" || header.ID != "s1" {
		t.Fatalf("first line is not a session header: %+v", header)
	}
	var ev store.Event
	if err := json.Unmarshal([]byte(lines[1]), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Seq != 0 || ev.Content != "question" {
		t.Fatalf("event line is wrong: %+v", ev)
	}
}

func TestSummarizeIgnoresAsides(t *testing.T) {
	session := &store.Session{Events: []store.Event{
		{Type: "todo", Items: []store.TodoItem{{Content: "write", Status: "pending"}}},
		{Type: "notice", Content: "the world was rolled back"},
		{Type: "message", Role: "assistant", Input: 10, Cached: 2, Output: 5},
	}}
	summary := store.Summarize(session)
	if summary.Turns != 1 || summary.Input != 10 || summary.Output != 5 {
		t.Fatalf("summary = %+v", summary)
	}

	bare := store.Summarize(&store.Session{Events: []store.Event{
		{Type: "todo", Items: []store.TodoItem{{Content: "write", Status: "pending"}}},
		{Type: "notice", Content: "aside"},
	}})
	if bare.Turns != 0 || bare.Input != 0 || bare.Output != 0 {
		t.Fatalf("asides only, yet they were counted in the summary: %+v", bare)
	}
}
