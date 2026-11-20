package store

import "testing"

// todo / notice 不参与重建 prompt。
func TestMessagesFiltersTodoAndNotice(t *testing.T) {
	home(t)
	session, err := Open(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Append(
		Event{Role: "user", Content: "问"},
		Event{Type: "todo", Dir: "in", Items: []TodoItem{{Content: "写 main.go", Status: "pending"}}},
		Event{Type: "notice", Dir: "out", Content: "世界已回退"},
		Event{Role: "assistant", Content: "答"},
	); err != nil {
		t.Fatal(err)
	}
	messages := session.Messages()
	if len(messages) != 2 {
		t.Fatalf("Messages 应当只剩 2 条，得到 %d：%+v", len(messages), messages)
	}
	if messages[0].Role != "user" || messages[1].Role != "assistant" {
		t.Fatalf("Messages = %+v", messages)
	}
}

// LastFsSeq 取最大的 fs_seq；没有就是 0。
func TestLastFsSeqTakesMaximum(t *testing.T) {
	home(t)
	session, err := Open(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if got := session.LastFsSeq(); got != 0 {
		t.Fatalf("空会话 LastFsSeq = %d", got)
	}
	if err := session.Append(
		Event{Role: "tool", FsSeq: 3},
		Event{Role: "tool", FsSeq: 9},
		Event{Role: "tool", FsSeq: 4},
	); err != nil {
		t.Fatal(err)
	}
	if got := session.LastFsSeq(); got != 9 {
		t.Fatalf("LastFsSeq = %d", got)
	}
}

// todo 事件能写能读，顺序原样保留；LastTodo 取最后一条。
func TestTodoEventRoundTripAndLastTodo(t *testing.T) {
	home(t)
	session, err := Open(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	first := []TodoItem{
		{Content: "写 main.go", Status: "pending"},
		{Content: "跑测试", Status: "in_progress"},
		{Content: "改 README", Status: "done"},
	}
	second := []TodoItem{{Content: "复查", Status: "done"}}
	if err := session.Append(
		Event{Type: "todo", Dir: "in", Items: first},
		Event{Type: "todo", Dir: "in", Items: second},
	); err != nil {
		t.Fatal(err)
	}

	loaded, err := Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 2 {
		t.Fatalf("读到 %d 条", len(loaded.Events))
	}
	if loaded.Events[0].Type != "todo" || loaded.Events[0].Dir != "in" {
		t.Fatalf("事件类型/方向不对：%+v", loaded.Events[0])
	}
	if len(loaded.Events[0].Items) != 3 || loaded.Events[0].Items[1].Content != "跑测试" ||
		loaded.Events[0].Items[1].Status != "in_progress" {
		t.Fatalf("清单没按顺序读回来：%+v", loaded.Events[0].Items)
	}

	items, ok := loaded.LastTodo()
	if !ok || len(items) != 1 || items[0].Content != "复查" {
		t.Fatalf("LastTodo = %+v, %v", items, ok)
	}
}

// 渲染：pending / in_progress / done 三种记号，两个空格缩进。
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
