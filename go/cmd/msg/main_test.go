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

// 挂载点的来源：显式 flag 优先，缺省是用户名与工程目录名；非法就报错，
// 错误里必须说清是哪一项、为什么。
func TestResolveMount(t *testing.T) {
	workspace := filepath.Join("work", "ReAssay")
	mount, err := resolveMount("alice", "proj", workspace)
	if err != nil {
		t.Fatalf("resolveMount: %v", err)
	}
	if mount.Owner != "alice" || mount.Project != "proj" {
		t.Fatalf("mount = %+v", mount)
	}

	// project 缺省取工程根目录的 base name。
	mount, err = resolveMount("alice", "", workspace)
	if err != nil {
		t.Fatalf("resolveMount defaults: %v", err)
	}
	if mount.Project != "ReAssay" {
		t.Fatalf("default project = %q, want ReAssay", mount.Project)
	}
	// owner 缺省（空串）取操作系统用户名，且必须是能挂载的名字。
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
		{"", "proj", ""}, // owner 空 = 取默认，不算非法输入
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

// 清单事件必须落在「要调 todo」之后、「工具结果」之前，不能跑到本轮提问前面。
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

// 读事件必须落在「要调什么」之后、「结果是什么」之前；同一次调用读两次
// 就留两条，读是事件不是状态。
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
			// read 工具那条路 filesystem 拿不到 call，由调用方补齐。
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

// 判据是「链尾是撤销记录，且它的 seq 大于会话最后一次写入」。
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

// 工具回显：exit/耗时永远有；段数只在多段时出现。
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
