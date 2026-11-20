package store

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ev(session, provider, model, role, content string) Event {
	return Event{Session: session, Provider: provider, Model: model, Role: role, Content: content}
}

// 空日志：第一段是 s1。
func TestFirstSessionIsS1(t *testing.T) {
	id, history := Current(nil, "deepseek", "deepseek-flash", "")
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
	id, history := Current(events, "deepseek", "flash", "")
	if id != "s1" {
		t.Fatalf("应当接在 s1，得到 %q", id)
	}
	if len(history) != 2 || history[0].Content != "第一问" || history[1].Role != "assistant" {
		t.Fatalf("历史不对：%+v", history)
	}
}

// 换模型 = 断开了 = 新的一段，历史从空开始。
// 换工程目录也是新的一段：5×2 的十个工程共用一个日志文件，但对话不能串。
func TestWorkspaceSwitchStartsNewSession(t *testing.T) {
	events := []Event{
		{Session: "s1", Workspace: "/a", Provider: "deepseek", Model: "flash", Role: "user", Content: "问"},
		{Session: "s1", Workspace: "/a", Provider: "deepseek", Model: "flash", Role: "assistant", Content: "答"},
	}
	id, history := Current(events, "deepseek", "flash", "/b")
	if id != "s2" {
		t.Fatalf("换工程应当开新的一段 s2，得到 %q", id)
	}
	if len(history) != 0 {
		t.Fatalf("新的一段不该带旧历史：%+v", history)
	}
	if id, _ := Current(events, "deepseek", "flash", "/a"); id != "s1" {
		t.Fatalf("同一个工程应当接上 s1，得到 %q", id)
	}
}

func TestModelSwitchStartsNewSession(t *testing.T) {
	events := []Event{
		ev("s1", "deepseek", "flash", "user", "问"),
		ev("s1", "deepseek", "flash", "assistant", "答"),
	}
	id, history := Current(events, "deepseek", "pro", "")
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
	id, history := Current(events, "deepseek", "flash", "")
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
	if id, _ := Current(events, "b", "m", ""); id != "s10" {
		t.Fatalf("应当给 s10，得到 %q", id)
	}
}

// 一轮完整写进文件，读回来一字不差；一条事件一行。
func TestAppendAndLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "logs", "events.jsonl")
	line := "引号\" 和 \n 换行"
	if err := Append(path,
		ev("s1", "p", "m", "user", line),
		ev("s1", "p", "m", "assistant", "答")); err != nil {
		t.Fatal(err)
	}

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(raw), "\n"); got != 2 {
		t.Fatalf("两条事件应当两行，得到 %d 行", got)
	}

	events, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].Content != line {
		t.Fatalf("读回来不对：%+v", events)
	}
}

// 文件坏了要报错，不能把垃圾当成历史发出去。
func TestBrokenLogIsReported(t *testing.T) {
	path := filepath.Join(t.TempDir(), "events.jsonl")
	if err := os.WriteFile(path, []byte("这不是 json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Fatal("坏行被忽略了")
	}
}

// 不存在的日志就是空的，不是错误。
func TestMissingLogIsEmpty(t *testing.T) {
	events, err := Load(filepath.Join(t.TempDir(), "nope.jsonl"))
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
	_, history := Current(events, "p", "m", "")
	if len(history) != 4 {
		t.Fatalf("长度不对：%d", len(history))
	}
	for i, want := range []string{"一", "二", "三", "四"} {
		if history[i].Content != want {
			t.Fatalf("第 %d 条 = %q，想要 %q", i, history[i].Content, want)
		}
	}
}

// —— 汇总 ——

// 汇总只统计 assistant 事件，轮数 = 回答数。
func TestSummariesCountsPerSession(t *testing.T) {
	events := []Event{
		ev("s1", "p", "flash", "user", "问"),
		{Session: "s1", Provider: "p", Model: "flash", Role: "assistant", Content: "答", Input: 100, Cached: 80, Output: 10, TTFTMs: 300, Ms: 900},
		ev("s1", "p", "flash", "user", "再问"),
		{Session: "s1", Provider: "p", Model: "flash", Role: "assistant", Content: "再答", Input: 50, Cached: 40, Output: 5, TTFTMs: 100, Ms: 700},
		ev("s2", "p", "pro", "user", "别的"),
		{Session: "s2", Provider: "p", Model: "pro", Role: "assistant", Content: "答", Input: 10, Output: 2, Ms: 200},
	}

	sums := Summaries(events)
	if len(sums) != 2 {
		t.Fatalf("应当有 2 段，得到 %d", len(sums))
	}
	s := sums[0]
	if s.Session != "s1" || s.Turns != 2 || s.Input != 150 || s.Cached != 120 || s.Output != 15 {
		t.Fatalf("s1 汇总不对：%+v", s)
	}
	if s.AvgTTFT().Milliseconds() != 200 || s.AvgMs().Milliseconds() != 800 {
		t.Fatalf("s1 平均耗时不对：%v / %v", s.AvgTTFT(), s.AvgMs())
	}
	// s2 没测过 TTFT，平均应当留 0 而不是编一个数。
	if sums[1].AvgTTFT() != 0 {
		t.Fatalf("没测到 TTFT 时不该有平均值：%v", sums[1].AvgTTFT())
	}
}

// Find 取一段的全集；不存在的会话要报错。
func TestFind(t *testing.T) {
	events := []Event{
		ev("s1", "p", "m", "user", "一"),
		ev("s2", "p", "m", "user", "二"),
		ev("s1", "p", "m", "assistant", "三"),
	}
	got, err := Find(events, "s1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[1].Content != "三" {
		t.Fatalf("取错了：%+v", got)
	}
	if _, err := Find(events, "s9"); err == nil {
		t.Fatal("不存在的会话被接受了")
	}
}

// 项目根靠 .env 定位；找不到就退回起点。
func TestRoot(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Root(sub); got != sub {
		t.Fatalf("没有 .env 时应当退回起点，得到 %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("X=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Root(sub); got != dir {
		t.Fatalf("应当找到 %q，得到 %q", dir, got)
	}
}
