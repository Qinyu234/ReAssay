package compaction

import (
	"strings"
	"testing"
	"unicode/utf8"

	"reassay/store"
)

func message(seq int64, role, content string) store.Event {
	return store.Event{Seq: seq, Type: "message", Role: role, Content: content}
}

func TestLatestBoundary(t *testing.T) {
	if boundary := Latest(nil); boundary.Seq != 0 || boundary.Summary != "" {
		t.Fatalf("空历史边界 = %+v", boundary)
	}
	events := []store.Event{
		{Seq: 1, Type: "message", Role: "user", Content: "开始"},
		{Seq: 3, Type: "compact", Content: "旧摘要", Compact: &store.Compact{Summary: "旧摘要"}},
		{Seq: 7, Type: "compact", Content: "新摘要", Compact: &store.Compact{Summary: "字段旧值"}},
		{Seq: 8, Type: "message", Role: "assistant", Content: "继续"},
	}
	boundary := Latest(events)
	if boundary.Seq != 7 || boundary.Summary != "新摘要" {
		t.Fatalf("最新边界 = %+v", boundary)
	}
	fallback := Latest([]store.Event{{Seq: 2, Type: "compact", Compact: &store.Compact{Summary: "字段摘要"}}})
	if fallback.Seq != 2 || fallback.Summary != "字段摘要" {
		t.Fatalf("字段回退 = %+v", fallback)
	}
}

func TestTailAndOlder(t *testing.T) {
	var events []store.Event
	for seq := int64(1); seq <= 10; seq++ {
		events = append(events, message(seq, "user", "内容"))
	}
	boundary := Boundary{Seq: 5, Summary: "摘要"}
	tail := Tail(events, &boundary)
	if len(tail) != 5 || tail[0].Seq != 6 || tail[4].Seq != 10 {
		t.Fatalf("尾段 = %+v", tail)
	}
	older := Older(events, &boundary, 2)
	if len(older) != 3 || older[0].Seq != 6 || older[2].Seq != 8 {
		t.Fatalf("旧段 keepLast=2 = %+v", older)
	}
	if older := Older(events, &boundary, 10); len(older) != 0 {
		t.Fatalf("全部保留时旧段应为空：%+v", older)
	}
	if older := Older(events, &boundary, 0); len(older) != 5 {
		t.Fatalf("keepLast=0 应保留整段尾历史：%+v", older)
	}
	all := Tail(events, nil)
	if len(all) != 10 {
		t.Fatalf("无边界应返回全部：%d", len(all))
	}
	if len(Tail(events, &Boundary{})) != 10 {
		t.Fatal("零边界应返回全部")
	}
}

func TestTranscriptKeepsNewestAndSkipsKill(t *testing.T) {
	events := []store.Event{
		message(1, "user", "旧请求"),
		message(2, "assistant", "旧回答"),
		{Seq: 3, Type: "kill", Role: "system", Content: "内部终止原因"},
		{Seq: 4, Type: "tool", Role: "tool", Content: strings.Repeat("结果", 2000)},
		message(5, "user", "最新请求"),
	}
	text := Transcript(events, 300)
	if len(text) > 300 {
		t.Fatalf("摘要长度 = %d，超过上限", len(text))
	}
	if !utf8.ValidString(text) {
		t.Fatal("截断后不是合法 UTF-8")
	}
	if strings.Contains(text, "内部终止原因") {
		t.Fatal("Transcript 不能包含 kill 原因")
	}
	if !strings.Contains(text, "最新请求") {
		t.Fatalf("截断应保留最新内容：%q", text)
	}
	full := Transcript(events, 0)
	if strings.Contains(full, "内部终止原因") {
		t.Fatal("默认长度下也不能包含 kill 原因")
	}
}

func TestTranscriptRendersToolCalls(t *testing.T) {
	events := []store.Event{
		message(1, "user", "读文件"),
		{
			Seq:     2,
			Type:    "message",
			Role:    "assistant",
			Content: "我来读取。",
			ToolCalls: []store.ToolCall{
				{ID: "call-1", Name: "read", Arguments: `{"path":"go/llm/llm.go"}`},
			},
		},
		{Seq: 3, Type: "message", Role: "tool", ToolCallID: "call-1", Content: "文件内容"},
	}
	text := Transcript(events, 0)
	for _, want := range []string{"用户: 读文件", "助手: 我来读取。", "read", "go/llm/llm.go", "工具结果 read", "文件内容"} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q：%q", want, text)
		}
	}
}

func TestDeterministicSummary(t *testing.T) {
	events := []store.Event{
		{Seq: 1, Type: "message", Role: "user", Content: "实现登录"},
		{Seq: 2, Type: "message", Role: "assistant", Content: "先看代码",
			FsChanged: []string{"go/auth.go"},
			Read:      &store.ReadRef{Path: "go/session.go"}},
		{Seq: 3, Type: "read", Read: &store.ReadRef{Path: "go/user.go"}},
		{Seq: 4, Type: "tool", Operation: &store.Operation{Kind: "bash", Command: "go test ./...", Writes: false}},
		{Seq: 5, Type: "message", Role: "tool",
			Operation: &store.Operation{Kind: "write", Path: "go/login.go", Writes: true, Command: "apply"}},
		{Seq: 6, Type: "todo", Items: []store.TodoItem{
			{Content: "写测试", Status: "in_progress"},
			{Content: "读代码", Status: "done"},
		}},
		{Seq: 7, Type: "kill", Content: "秘密终止原因"},
	}
	text := Deterministic(events, 0)
	for _, want := range []string{
		"目标：实现登录",
		"改动文件：",
		"- go/auth.go",
		"- go/login.go",
		"读取文件：",
		"- go/session.go",
		"- go/user.go",
		"执行命令：",
		"- go test ./...",
		"- apply",
		"待办：",
		"- [ ] 写测试",
		"- [x] 读代码",
		"剩余工作：",
		"- 写测试",
	} {
		if !strings.Contains(text, want) {
			t.Fatalf("缺少 %q：\n%s", want, text)
		}
	}
	if strings.Contains(text, "秘密终止原因") {
		t.Fatal("确定性摘要不能包含 kill 原因")
	}
	bounded := Deterministic(events, 120)
	if len(bounded) > 120 || !utf8.ValidString(bounded) {
		t.Fatalf("有界摘要 = %d 字节，合法=%v", len(bounded), utf8.ValidString(bounded))
	}
}

func TestShouldCompact(t *testing.T) {
	if ShouldCompact(100, 100) != true {
		t.Fatal("达到上限应当压缩")
	}
	if ShouldCompact(101, 100) != true {
		t.Fatal("超过上限应当压缩")
	}
	if ShouldCompact(99, 100) != false {
		t.Fatal("未达上限不应压缩")
	}
	if ShouldCompact(100, 0) != false {
		t.Fatal("未配置上限不应压缩")
	}
}
