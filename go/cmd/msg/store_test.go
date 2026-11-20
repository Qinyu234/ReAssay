package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func withRoot(t *testing.T) string {
	t.Helper()
	old := projectRoot
	projectRoot = t.TempDir()
	t.Cleanup(func() { projectRoot = old })
	return projectRoot
}

func ev(session, provider, model, role, content string) Event {
	return Event{Session: session, Provider: provider, Model: model, Role: role, Content: content}
}

// 空日志：第一段是 s1。
func TestFirstSessionIsS1(t *testing.T) {
	id, history := currentSession(nil, "deepseek", "deepseek-flash")
	if id != "s1" || len(history) != 0 {
		t.Fatalf("得到 %q / %d 条历史", id, len(history))
	}
}

// 同一个 provider*model 连续发：接在同一段上，历史完整。
func TestContiguousMessagesShareSession(t *testing.T) {
	events := []Event{
		ev("s1", "deepseek", "flash", "user", "第一问"),
		ev("s1", "deepseek", "flash", "assistant", "第一答"),
	}
	id, history := currentSession(events, "deepseek", "flash")
	if id != "s1" {
		t.Fatalf("应当接在 s1，得到 %q", id)
	}
	if len(history) != 2 || history[0].Text != "第一问" || history[1].Role != "assistant" {
		t.Fatalf("历史不对：%+v", history)
	}
}

// 换模型 = 断开了 = 新的一段，历史从空开始。
func TestModelSwitchStartsNewSession(t *testing.T) {
	events := []Event{
		ev("s1", "deepseek", "flash", "user", "问"),
		ev("s1", "deepseek", "flash", "assistant", "答"),
	}
	id, history := currentSession(events, "deepseek", "pro")
	if id != "s2" {
		t.Fatalf("应当开新的一段 s2，得到 %q", id)
	}
	if len(history) != 0 {
		t.Fatalf("新的一段不该带旧历史：%+v", history)
	}
}

// 切走再切回来，也是新的一段：不连续就不续。
func TestSwitchingBackStartsNewSession(t *testing.T) {
	events := []Event{
		ev("s1", "deepseek", "flash", "user", "问"),
		ev("s1", "deepseek", "flash", "assistant", "答"),
		ev("s2", "openai", "gpt", "user", "另一个"),
		ev("s2", "openai", "gpt", "assistant", "答"),
	}
	id, history := currentSession(events, "deepseek", "flash")
	if id != "s3" {
		t.Fatalf("切回来应当是新的一段 s3，得到 %q", id)
	}
	if len(history) != 0 {
		t.Fatalf("不该自动接着旧的那段：%+v", history)
	}
}

// 编号只看最大的那个，不重号。
func TestSessionIDsKeepIncreasing(t *testing.T) {
	events := []Event{
		ev("s9", "a", "m", "user", "x"),
		ev("s9", "a", "m", "assistant", "y"),
	}
	if id, _ := currentSession(events, "b", "m"); id != "s10" {
		t.Fatalf("应当给 s10，得到 %q", id)
	}
}

// 一轮完整写进文件，读回来一字不差。
func TestAppendAndLoad(t *testing.T) {
	withRoot(t)
	path, err := eventsPath()
	if err != nil {
		t.Fatal(err)
	}
	line := "引号\" 和 \n 换行"
	if err := appendEvents(path,
		ev("s1", "p", "m", "user", line),
		ev("s1", "p", "m", "assistant", "答")); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// 一条事件一行：内容里的换行不能破坏格式。
	if got := strings.Count(string(raw), "\n"); got != 2 {
		t.Fatalf("两条事件应当两行，得到 %d 行", got)
	}

	events, err := loadEvents(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].Content != line {
		t.Fatalf("读回来不对：%+v", events)
	}
}

// 文件坏了要报错，不能把垃圾当成历史发出去。
func TestBrokenLogIsReported(t *testing.T) {
	root := withRoot(t)
	dir := filepath.Join(root, "logs")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "events.jsonl")
	if err := os.WriteFile(path, []byte("这不是 json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := loadEvents(path); err == nil {
		t.Fatal("坏行被忽略了")
	}
}

// 不存在的日志就是空的，不是错误。
func TestMissingLogIsEmpty(t *testing.T) {
	withRoot(t)
	path, err := eventsPath()
	if err != nil {
		t.Fatal(err)
	}
	events, err := loadEvents(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 0 {
		t.Fatalf("应当是空的，得到 %d 条", len(events))
	}
}

// 历史里的消息顺序必须和日志一致。
func TestHistoryKeepsOrder(t *testing.T) {
	events := []Event{
		ev("s1", "p", "m", "user", "一"),
		ev("s1", "p", "m", "assistant", "二"),
		ev("s1", "p", "m", "user", "三"),
		ev("s1", "p", "m", "assistant", "四"),
	}
	_, history := currentSession(events, "p", "m")
	want := []string{"一", "二", "三", "四"}
	if len(history) != len(want) {
		t.Fatalf("长度不对：%d", len(history))
	}
	for i, m := range history {
		if m.Text != want[i] {
			t.Fatalf("第 %d 条 = %q，想要 %q", i, m.Text, want[i])
		}
	}
}
