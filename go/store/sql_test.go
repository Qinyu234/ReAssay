package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

// openTest 是这一组测试的入口：设了 REASSAY_TEST_PG 就在 PostgreSQL 上跑，
// 否则开一个临时 SQLite 文件。两种库跑同一组断言，差异才藏不住。
func openTest(t *testing.T) *Store {
	t.Helper()
	if base := os.Getenv("REASSAY_TEST_PG"); base != "" {
		return openPostgresForTest(t, base)
	}
	return openSQLite(t)
}

// openSQLite 在 t.TempDir() 下开一个库。
func openSQLite(t *testing.T) *Store {
	t.Helper()
	return openAt(t, filepath.Join(t.TempDir(), "test.db"))
}

func openAt(t *testing.T, path string) *Store {
	t.Helper()
	if !filepath.IsAbs(path) {
		t.Fatalf("测试库要用绝对路径：%s", path)
	}
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

// 1. 同一个 (cwd, provider, model) 两次 Resume → 同一个会话 id。
func TestResumeSameCombo(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	first, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	second, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID() != second.ID() {
		t.Fatalf("同一个组合应当接着写，得到 %q 与 %q", first.ID(), second.ID())
	}
}

// 2. 换 model → 新会话，历史从空开始；换回来还能接上原来那段。
func TestResumeModelSwitch(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	first, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Append(Event{Role: "user", Content: "问"}); err != nil {
		t.Fatal(err)
	}
	second, err := st.Resume(`/work/a`, "deepseek", "pro")
	if err != nil {
		t.Fatal(err)
	}
	if second.ID() == first.ID() {
		t.Fatal("换模型应当开新会话")
	}
	if len(second.History()) != 0 {
		t.Fatalf("新会话不该带旧历史：%d 条", len(second.History()))
	}
	back, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if back.ID() != first.ID() || len(back.History()) != 1 {
		t.Fatalf("换回来应当接上 %s 的 1 条历史，得到 %s / %d 条",
			first.ID(), back.ID(), len(back.History()))
	}
}

// 3. Append 两条后 Load：seq 是 0、1，time 非零，payload 能还原。
func TestAppendAndLoad(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	session, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Append(
		Event{Role: "user", Content: "问"},
		Event{Role: "assistant", Content: "答", Input: 10, Output: 5},
	); err != nil {
		t.Fatal(err)
	}

	loaded, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 2 {
		t.Fatalf("读到 %d 条", len(loaded.Events))
	}
	if loaded.Events[0].Seq != 0 || loaded.Events[1].Seq != 1 {
		t.Fatalf("seq 应当从 0 开始密集编号：%d %d", loaded.Events[0].Seq, loaded.Events[1].Seq)
	}
	if loaded.Events[0].Time == 0 || loaded.Events[1].Time == 0 {
		t.Fatal("time 没填")
	}
	if loaded.Events[0].Type != "message" {
		t.Fatalf("默认 type 应当是 message，得到 %q", loaded.Events[0].Type)
	}

	var ev Event
	var payload string
	if err := st.db.QueryRow(
		st.q("select payload from events where session_id = ? and seq = 0"), session.ID()).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(payload), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Seq != 0 || ev.Role != "user" || ev.Content != "问" || ev.Time == 0 {
		t.Fatalf("payload 还原不对：%+v", ev)
	}
}

// 4. List 两段会话 + Summarize：轮数/输入/输出与写入一致。
func TestListAndSummarize(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	first, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Append(
		Event{Role: "user", Content: "问"},
		Event{Role: "assistant", Content: "答", Input: 100, Cached: 40, Output: 20, TTFTMs: 300, Ms: 900},
	); err != nil {
		t.Fatal(err)
	}
	second, err := st.Resume(`/work/b`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := second.Append(
		Event{Role: "user", Content: "问"},
		Event{Role: "assistant", Content: "答", Input: 50, Cached: 10, Output: 7, TTFTMs: 100, Ms: 200},
	); err != nil {
		t.Fatal(err)
	}

	sessions, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Fatalf("列出 %d 段，want 2", len(sessions))
	}
	want := map[string]Summary{
		first.ID():  {Turns: 1, Input: 100, Cached: 40, Output: 20, TTFTMs: 300, Ms: 900},
		second.ID(): {Turns: 1, Input: 50, Cached: 10, Output: 7, TTFTMs: 100, Ms: 200},
	}
	for _, session := range sessions {
		summary := Summarize(session)
		w := want[session.ID()]
		if summary.Turns != w.Turns || summary.Input != w.Input ||
			summary.Cached != w.Cached || summary.Output != w.Output {
			t.Fatalf("%s 汇总不对：%+v, want %+v", session.ID(), summary, w)
		}
		if summary.AvgTTFT() != time.Duration(w.TTFTMs/w.Turns)*time.Millisecond ||
			summary.AvgMs() != time.Duration(w.Ms/w.Turns)*time.Millisecond {
			t.Fatalf("%s 平均耗时不对：%v %v", session.ID(), summary.AvgTTFT(), summary.AvgMs())
		}
	}
}

// 5. LastFsSeq / LastTodo / Messages：todo 与 notice 不进 Messages。
func TestAsidesAndLastValues(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	session, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	first := []TodoItem{
		{Content: "写 main.go", Status: "pending"},
		{Content: "跑测试", Status: "in_progress"},
	}
	second := []TodoItem{{Content: "复查", Status: "done"}}
	if err := session.Append(
		Event{Role: "user", Content: "问"},
		Event{Role: "tool", FsSeq: 3},
		Event{Type: "todo", Dir: "in", Items: first},
		Event{Type: "todo", Dir: "in", Items: second},
		Event{Type: "notice", Dir: "out", Content: "世界被回退过"},
		Event{Role: "assistant", Content: "答", FsSeq: 9},
		Event{Role: "tool", FsSeq: 4},
	); err != nil {
		t.Fatal(err)
	}

	loaded, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if got := loaded.LastFsSeq(); got != 9 {
		t.Fatalf("LastFsSeq = %d, want 9", got)
	}
	items, ok := loaded.LastTodo()
	if !ok || len(items) != 1 || items[0].Content != "复查" {
		t.Fatalf("LastTodo = %+v, %v", items, ok)
	}
	messages := loaded.Messages()
	for _, ev := range messages {
		if ev.Type == "todo" || ev.Type == "notice" {
			t.Fatalf("旁注混进了 Messages：%+v", ev)
		}
	}
	if len(messages) != 4 {
		t.Fatalf("Messages 应当有 4 条消息，得到 %d", len(messages))
	}
}

// 6. 两个连接同时 Append：WAL + busy_timeout 生效，不报 locked，seq 不重复。
func TestConcurrentAppendAcrossConnections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	firstStore := openAt(t, path)
	defer firstStore.Close()
	session, err := firstStore.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}

	// 第二个 *sql.DB，也就是第二个连接池。
	secondStore := openAt(t, path)
	defer secondStore.Close()
	first, err := firstStore.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	second, err := secondStore.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}

	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, pair := range []struct {
		session *Session
		content string
	}{{first, "甲"}, {second, "乙"}} {
		wg.Add(1)
		go func(session *Session, content string) {
			defer wg.Done()
			errs <- session.Append(Event{Role: "user", Content: content})
		}(pair.session, pair.content)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}

	loaded, err := firstStore.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 2 {
		t.Fatalf("读到 %d 条，want 2", len(loaded.Events))
	}
	seen := map[int64]bool{}
	for _, ev := range loaded.Events {
		if seen[ev.Seq] {
			t.Fatalf("seq 重复：%d", ev.Seq)
		}
		seen[ev.Seq] = true
	}
	if !seen[0] || !seen[1] {
		t.Fatalf("seq 应当是 0 和 1，得到 %v", seen)
	}
}

// 7. 写一轮 → 关库 → 重开 → 读回：事件形状里的字段一个都不丢。
func TestReopenKeepsAllFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "roundtrip.db")
	st := openAt(t, path)
	session, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}

	want := []Event{
		{
			Type: "message", Dir: "out", ID: "a", Role: "user", Content: "问",
		},
		{
			Type: "message", Dir: "in", ID: "b", Parent: "a", Role: "assistant", Content: "答",
			Ms: 900, TTFTMs: 300, Input: 100, Cached: 40, CacheWrite: 5, Output: 20,
			FsSeq: 9, FsChanged: []string{"a.txt", "b.txt"}, FsGroup: "g1",
			FsAtoms: []AtomRef{
				{Stage: 1, Seq: 7, Exit: 0},
				{Stage: 2, Seq: 8, Exit: 1},
				{Stage: 3, Skipped: true},
			},
			ToolCalls: []ToolCall{{ID: "c1", Name: "bash", Arguments: `{"command":"echo hi"}`}},
		},
		{
			Type: "todo", Dir: "in", ID: "c", Parent: "b",
			Items: []TodoItem{
				{Content: "写 main.go", Status: "pending"},
				{Content: "跑测试", Status: "in_progress"},
			},
		},
		{
			Type: "message", Dir: "out", ID: "d", Parent: "c", Role: "tool", Content: "ok",
			ToolCallID: "c1", FsSeq: 7, FsGroup: "g1",
		},
		{
			Type: "message", Dir: "in", ID: "e", Parent: "d", Role: "assistant", Content: "完",
			Ms: 100, TTFTMs: 50, Input: 10, Cached: 2, Output: 3,
		},
	}
	if err := session.Append(want...); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}

	reopened := openAt(t, path)
	defer reopened.Close()
	loaded, err := reopened.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Header.ID != session.ID() || loaded.Header.Provider != "deepseek" ||
		loaded.Header.Model != "flash" || loaded.Header.Cwd != `/work/a` ||
		loaded.Header.CreatedAt == 0 {
		t.Fatalf("会话头丢了：%+v", loaded.Header)
	}
	if len(loaded.Events) != len(want) {
		t.Fatalf("读到 %d 条，want %d", len(loaded.Events), len(want))
	}
	for i := range want {
		want[i].Seq = int64(i)
		if loaded.Events[i].Time == 0 {
			t.Fatalf("第 %d 条 time 没填", i)
		}
		loaded.Events[i].Time = 0
		if !reflect.DeepEqual(loaded.Events[i], want[i]) {
			t.Fatalf("第 %d 条字段丢了：\n got %+v\nwant %+v", i, loaded.Events[i], want[i])
		}
	}
}

// nextID 撞主键时靠 isUnique 重试，这里确认 modernc 的扩展错误码认得出。
func TestIsUniqueRecognizesPrimaryKeyConflict(t *testing.T) {
	st := openSQLite(t)
	defer st.Close()
	now := time.Now().UnixMilli()
	if _, err := st.db.Exec(st.q(sqlInsertSession),
		"s1", "deepseek", "flash", "--a--", "/a", now, now); err != nil {
		t.Fatal(err)
	}
	_, err := st.db.Exec(st.q(sqlInsertSession),
		"s1", "deepseek", "flash", "--a--", "/a", now, now)
	if err == nil {
		t.Fatal("重复主键没有报错")
	}
	if !isUnique(err) {
		t.Fatalf("没认出主键冲突：%v", err)
	}
}

// 地址规则：空 → 默认库；只收文件路径；postgres:// 明确报「没编 PG 驱动」。
func TestDatabasePath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("REASSAY_HOME", home)
	defaultPath := filepath.Join(home, "reassay.db")
	plain := filepath.Join(t.TempDir(), "a.db")

	cases := []struct {
		url  string
		want string
	}{
		{"", defaultPath},
		{plain, plain},
	}
	for _, c := range cases {
		got, err := databasePath(c.url)
		if err != nil {
			t.Errorf("databasePath(%q): %v", c.url, err)
			continue
		}
		if got != c.want {
			t.Errorf("databasePath(%q) = %q, want %q", c.url, got, c.want)
		}
	}

	bad := []struct {
		url  string
		says string
	}{
		{"sqlite:/tmp/a.db", "不认识的库地址"},
		{"mysql://u:p@localhost/db", "不认识的库地址"},
		{"http://127.0.0.1/db", "不认识的库地址"},
	}
	for _, c := range bad {
		got, err := databasePath(c.url)
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("databasePath(%q) = %q, %v；应当报 %q", c.url, got, err, c.says)
		}
	}

	// 连接串归 PostgreSQL，不走文件路径这条路。
	for _, url := range []string{"postgres://u:p@localhost/db", "postgresql://u:p@localhost/db"} {
		if !isPostgresURL(url) {
			t.Errorf("%q 应当被认成 PostgreSQL", url)
		}
	}
}
