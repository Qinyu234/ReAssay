package main

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"reassay/agent"
	"reassay/filesystem"
	"reassay/llm"
	"reassay/store"
	"reassay/world"
)

func TestResolveMount(t *testing.T) {
	workspace := filepath.Join("work", "ReAssay")
	mount, err := resolveMount("alice", "proj", workspace)
	if err != nil {
		t.Fatalf("resolveMount: %v", err)
	}
	if mount.Owner != "alice" || mount.Project != "proj" {
		t.Fatalf("mount = %+v", mount)
	}

	mount, err = resolveMount("alice", "", workspace)
	if err != nil {
		t.Fatalf("resolveMount defaults: %v", err)
	}
	if mount.Project != "ReAssay" {
		t.Fatalf("default project = %q, want ReAssay", mount.Project)
	}
	owner := defaultOwner()
	if !validMountName(owner) {
		t.Fatalf("default owner = %q", owner)
	}

	cases := []struct {
		owner, project string
		want           string
	}{
		{"alice", "..", "-project"},
		{"alice", "a/b", "-project"},
		{"alice", "中文", "-project"},
		{"../alice", "proj", "-owner"},
		{"", "proj", ""},
	}
	for _, c := range cases {
		_, err := resolveMount(c.owner, c.project, workspace)
		if c.want == "" {
			if err != nil {
				t.Errorf("resolveMount(%q, %q) = %v, want the default owner", c.owner, c.project, err)
			}
			continue
		}
		if err == nil {
			t.Errorf("resolveMount(%q, %q) was accepted", c.owner, c.project)
			continue
		}
		if !strings.Contains(err.Error(), c.want) {
			t.Errorf("resolveMount(%q, %q) error = %v, want it to mention %q", c.owner, c.project, err, c.want)
		}
	}
}

func TestValidMountName(t *testing.T) {
	for _, name := range []string{"alice", "Alice-1", "a_b", "0"} {
		if !validMountName(name) {
			t.Errorf("%q should be valid", name)
		}
	}
	for _, name := range []string{"", ".", "..", "a/b", `a\b`, "a b", "中文", "a.b"} {
		if validMountName(name) {
			t.Errorf("%q should be invalid", name)
		}
	}
}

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

func TestWithTodoLeavesSystemAlone(t *testing.T) {
	session := &store.Session{Events: []store.Event{{Type: "message", Role: "user", Content: "问"}}}
	if got := withTodo("你是助手", session); got != "你是助手" {
		t.Fatalf("System = %q", got)
	}
	if got := withTodo("", session); got != "" {
		t.Fatalf("System = %q", got)
	}
}

func TestToEventsPlacesTodoInsideTheTurn(t *testing.T) {
	msgs := []llm.Message{
		{Role: "user", Text: "做事"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "c1", Name: "todo"}}},
		{Role: "tool", ToolCallID: "c1", Text: "☐ 写文件"},
		{Role: "assistant", Text: "好了"},
	}
	fs := map[string]agent.Result{
		"c1": {Todo: []agent.TodoItem{{Content: "写文件", Status: "pending"}}},
	}
	events := toEvents(msgs, &llm.Response{}, 0, "", fs)
	got := make([]string, 0, len(events))
	for _, ev := range events {
		kind := ev.Type
		if ev.Type == "message" {
			kind = ev.Role
		}
		got = append(got, kind)
	}
	want := []string{"user", "assistant", "todo", "tool", "assistant"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("事件顺序 = %v, want %v", got, want)
	}
}

func TestToEventsPlacesReadsBetweenCallAndResult(t *testing.T) {
	msgs := []llm.Message{
		{Role: "user", Text: "看看"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "c1", Name: "read"}}},
		{Role: "tool", ToolCallID: "c1", Text: "1\tfoo"},
		{Role: "assistant", Text: "看完了"},
	}
	fs := map[string]agent.Result{
		"c1": {Reads: []filesystem.Read{
			{Path: "a.txt", Digest: "d", Lines: 1, Via: "read", Call: "c1"},
			{Path: "a.txt", Digest: "d", Lines: 1, Via: "read"},
		}},
	}
	events := toEvents(msgs, &llm.Response{}, 0, "", fs)
	got := make([]string, 0, len(events))
	for _, ev := range events {
		kind := ev.Type
		if ev.Type == "message" {
			kind = ev.Role
		}
		got = append(got, kind)
	}
	want := []string{"user", "assistant", "read", "read", "tool", "assistant"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("事件顺序 = %v, want %v", got, want)
	}
	for _, ev := range events {
		if ev.Type != "read" {
			continue
		}
		if ev.Read == nil || ev.Read.Path != "a.txt" || ev.Read.Via != "read" || ev.Read.Call != "c1" {
			t.Fatalf("读事件映射不对：%+v", ev.Read)
		}
	}
}

func TestRollbackNotice(t *testing.T) {
	cases := []struct {
		name   string
		tail   world.Record
		ok     bool
		lastFs int64
		want   string
	}{
		{
			name: "撤销在会话之后",
			tail: world.Record{Seq: 5, Kind: world.KindUndo}, ok: true, lastFs: 3,
			want: "世界在会话之后被回退过（链尾 #5 是一次撤销）；不要假定上次改动还在。",
		},
		{
			name: "撤销在会话之前",
			tail: world.Record{Seq: 3, Kind: world.KindUndo}, ok: true, lastFs: 5,
			want: "",
		},
		{
			name: "链尾是普通写",
			tail: world.Record{Seq: 9}, ok: true, lastFs: 3,
			want: "",
		},
		{
			name: "空链",
			ok:   false, lastFs: 0,
			want: "",
		},
	}
	for _, c := range cases {
		if got := rollbackNotice(c.tail, c.ok, c.lastFs); got != c.want {
			t.Errorf("%s: rollbackNotice = %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAtomNote(t *testing.T) {
	if got, want := atomNote(agent.Result{ExitCode: 0}), "exit 0 · 0s"; got != want {
		t.Fatalf("只读调用 atomNote = %q, want %q", got, want)
	}

	single := atomNote(agent.Result{ExitCode: 0, Wall: time.Second, Atoms: []filesystem.Atom{{Stage: 1}}})
	if want := "exit 0 · 1s"; single != want {
		t.Fatalf("单段 atomNote = %q, want %q", single, want)
	}

	multi := atomNote(agent.Result{
		ExitCode: 1, Wall: 1500 * time.Millisecond,
		Atoms: []filesystem.Atom{{Stage: 1}, {Stage: 2}, {Stage: 3}},
		Seq:   7, Cwd: "app", Truncated: true, FullPath: "/tmp/full.txt",
	})
	want := "exit 1 · 1.5s · 3 段 · 链 #7 · 在 app · 输出截断，全文 /tmp/full.txt"
	if multi != want {
		t.Fatalf("多段 atomNote = %q, want %q", multi, want)
	}
}
