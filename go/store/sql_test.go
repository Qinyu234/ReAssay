package store

import (
	"encoding/json"
	"path/filepath"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"
)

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
		t.Fatalf("the same combination should continue the same session, got %q and %q", first.ID(), second.ID())
	}
}

func TestResumeModelSwitch(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	first, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Append(Event{Role: "user", Content: "ask"}); err != nil {
		t.Fatal(err)
	}
	second, err := st.Resume(`/work/a`, "deepseek", "pro")
	if err != nil {
		t.Fatal(err)
	}
	if second.ID() == first.ID() {
		t.Fatal("switching models should start a new session")
	}
	if len(second.History()) != 0 {
		t.Fatalf("a new session should not carry old history: %d records", len(second.History()))
	}
	back, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if back.ID() != first.ID() || len(back.History()) != 1 {
		t.Fatalf("switching back should reconnect to the 1 record of history for %s, got %s / %d records",
			first.ID(), back.ID(), len(back.History()))
	}
}

func TestAppendAndLoad(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	session, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Append(
		Event{Role: "user", Content: "ask"},
		Event{Role: "assistant", Content: "answer", Input: 10, Output: 5},
	); err != nil {
		t.Fatal(err)
	}

	loaded, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 2 {
		t.Fatalf("read %d records", len(loaded.Events))
	}
	if loaded.Events[0].Seq != 0 || loaded.Events[1].Seq != 1 {
		t.Fatalf("seq should be densely numbered from 0: %d %d", loaded.Events[0].Seq, loaded.Events[1].Seq)
	}
	if loaded.Events[0].Time == 0 || loaded.Events[1].Time == 0 {
		t.Fatal("time is not set")
	}
	if loaded.Events[0].Type != "message" {
		t.Fatalf("default type should be message, got %q", loaded.Events[0].Type)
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
	if ev.Seq != 0 || ev.Role != "user" || ev.Content != "ask" || ev.Time == 0 {
		t.Fatalf("payload restored incorrectly: %+v", ev)
	}
}

func TestListAndSummarize(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	first, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Append(
		Event{Role: "user", Content: "ask"},
		Event{Role: "assistant", Content: "answer", Input: 100, Cached: 40, Output: 20, TTFTMs: 300, Ms: 900},
	); err != nil {
		t.Fatal(err)
	}
	second, err := st.Resume(`/work/b`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := second.Append(
		Event{Role: "user", Content: "ask"},
		Event{Role: "assistant", Content: "answer", Input: 50, Cached: 10, Output: 7, TTFTMs: 100, Ms: 200},
	); err != nil {
		t.Fatal(err)
	}

	sessions, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Fatalf("listed %d sessions, want 2", len(sessions))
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
			t.Fatalf("%s summary is wrong: %+v, want %+v", session.ID(), summary, w)
		}
		if summary.AvgTTFT() != time.Duration(w.TTFTMs/w.Turns)*time.Millisecond ||
			summary.AvgMs() != time.Duration(w.Ms/w.Turns)*time.Millisecond {
			t.Fatalf("%s average timing is wrong: %v %v", session.ID(), summary.AvgTTFT(), summary.AvgMs())
		}
	}
}

func TestAsidesAndLastValues(t *testing.T) {
	st := openTest(t)
	defer st.Close()
	session, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	first := []TodoItem{
		{Content: "write main.go", Status: "pending"},
		{Content: "run tests", Status: "in_progress"},
	}
	second := []TodoItem{{Content: "review", Status: "done"}}
	if err := session.Append(
		Event{Role: "user", Content: "ask"},
		Event{Role: "tool", FsSeq: 3},
		Event{Type: "todo", Dir: "in", Items: first},
		Event{Type: "todo", Dir: "in", Items: second},
		Event{Type: "notice", Dir: "out", Content: "the world was rolled back"},
		Event{Role: "assistant", Content: "answer", FsSeq: 9},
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
	if !ok || len(items) != 1 || items[0].Content != "review" {
		t.Fatalf("LastTodo = %+v, %v", items, ok)
	}
	messages := loaded.Messages()
	for _, ev := range messages {
		if ev.Type == "todo" || ev.Type == "notice" {
			t.Fatalf("asides leaked into Messages: %+v", ev)
		}
	}
	if len(messages) != 4 {
		t.Fatalf("Messages should have 4 messages, got %d", len(messages))
	}
}

func TestConcurrentAppendAcrossConnections(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	firstStore := openAt(t, path)
	defer firstStore.Close()
	session, err := firstStore.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}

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
	}{{first, "alpha"}, {second, "beta"}} {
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
		t.Fatalf("read %d records, want 2", len(loaded.Events))
	}
	seen := map[int64]bool{}
	for _, ev := range loaded.Events {
		if seen[ev.Seq] {
			t.Fatalf("duplicate seq: %d", ev.Seq)
		}
		seen[ev.Seq] = true
	}
	if !seen[0] || !seen[1] {
		t.Fatalf("seq should be 0 and 1, got %v", seen)
	}
}

func TestReopenKeepsAllFields(t *testing.T) {
	path := filepath.Join(t.TempDir(), "roundtrip.db")
	st := openAt(t, path)
	session, err := st.Resume(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}

	want := []Event{
		{
			Type: "message", Dir: "out", ID: "a", Role: "user", Content: "ask",
		},
		{
			Type: "message", Dir: "in", ID: "b", Parent: "a", Role: "assistant", Content: "answer",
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
				{Content: "write main.go", Status: "pending"},
				{Content: "run tests", Status: "in_progress"},
			},
		},
		{
			Type: "message", Dir: "out", ID: "d", Parent: "c", Role: "tool", Content: "ok",
			ToolCallID: "c1", FsSeq: 7, FsGroup: "g1",
		},
		{
			Type: "message", Dir: "in", ID: "e", Parent: "d", Role: "assistant", Content: "done",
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
		t.Fatalf("session header lost: %+v", loaded.Header)
	}
	if len(loaded.Events) != len(want) {
		t.Fatalf("read %d records, want %d", len(loaded.Events), len(want))
	}
	for i := range want {
		want[i].Seq = int64(i)
		if loaded.Events[i].Time == 0 {
			t.Fatalf("time is not set on record %d", i)
		}
		loaded.Events[i].Time = 0
		if !reflect.DeepEqual(loaded.Events[i], want[i]) {
			t.Fatalf("record %d lost fields:\n got %+v\nwant %+v", i, loaded.Events[i], want[i])
		}
	}
}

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
		t.Fatal("duplicate primary key did not report an error")
	}
	if !isUnique(err) {
		t.Fatalf("primary key conflict not recognized: %v", err)
	}
}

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
		{"sqlite:/tmp/a.db", "unrecognized database URL"},
		{"mysql://u:p@localhost/db", "unrecognized database URL"},
		{"http://127.0.0.1/db", "unrecognized database URL"},
	}
	for _, c := range bad {
		got, err := databasePath(c.url)
		if err == nil || !strings.Contains(err.Error(), c.says) {
			t.Errorf("databasePath(%q) = %q, %v, want %q", c.url, got, err, c.says)
		}
	}
}
