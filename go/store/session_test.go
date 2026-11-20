package store

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func home(t *testing.T) {
	t.Helper()
	t.Setenv("REASSAY_HOME", t.TempDir())
}

func TestProjectKey(t *testing.T) {
	cases := map[string]string{
		`C:\Users\Public\WorkPlace\ReAssay`: "--C-Users-Public-WorkPlace-ReAssay--",
		`/home/me/proj`:                     "--home-me-proj--",
		`/home/me/my proj`:                  "--home-me-my~0020proj--",
	}
	for cwd, want := range cases {
		if got := ProjectKey(cwd); got != want {
			t.Errorf("ProjectKey(%q) = %q, want %q", cwd, got, want)
		}
	}
}

func TestFirstSessionIsS1(t *testing.T) {
	home(t)
	session, err := Open(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if session.ID() != "s1" {
		t.Fatalf("第一段应当是 s1，得到 %q", session.ID())
	}
	if _, err := os.Stat(session.Path()); err != nil {
		t.Fatalf("会话文件没建出来：%v", err)
	}
}

func TestSameProviderModelContinues(t *testing.T) {
	home(t)
	first, err := Open(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Append(Event{Role: "user", Content: "问"}); err != nil {
		t.Fatal(err)
	}
	second, err := Open(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if second.ID() != first.ID() {
		t.Fatalf("同一个 provider*model 应当接着写，得到 %q 与 %q", second.ID(), first.ID())
	}
	if len(second.History()) != 1 {
		t.Fatalf("续写时应当带出历史，得到 %d 条", len(second.History()))
	}
}

func TestModelSwitchStartsNewFile(t *testing.T) {
	home(t)
	first, err := Open(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := first.Append(Event{Role: "user", Content: "问"}); err != nil {
		t.Fatal(err)
	}
	second, err := Open(`/work/a`, "deepseek", "pro")
	if err != nil {
		t.Fatal(err)
	}
	if second.ID() == first.ID() {
		t.Fatal("换模型应当开新文件")
	}
	if len(second.History()) != 0 {
		t.Fatalf("新的一段不该带旧历史：%d 条", len(second.History()))
	}
}

// 换工程目录是另一个 projectKey 目录，天然分开。
func TestProjectSwitchUsesAnotherDir(t *testing.T) {
	home(t)
	a, err := Open(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := a.Append(Event{Role: "user", Content: "问"}); err != nil {
		t.Fatal(err)
	}
	b, err := Open(`/work/b`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if b.ID() == a.ID() {
		t.Fatal("换工程应当另起一段")
	}
	if len(b.History()) != 0 {
		t.Fatalf("别的工程不该带历史：%d 条", len(b.History()))
	}
}

func TestAppendAssignsSeqAndTime(t *testing.T) {
	home(t)
	session, err := Open(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Append(
		Event{Role: "user", Content: "问"},
		Event{Role: "assistant", Content: "答"},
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
	if loaded.Events[0].Seq != 0 || loaded.Events[1].Seq != 1 {
		t.Fatalf("seq 应当从 0 开始密集编号：%d %d", loaded.Events[0].Seq, loaded.Events[1].Seq)
	}
	if loaded.Events[0].Time == 0 {
		t.Fatal("time 没填")
	}
	if loaded.Events[0].Type != "message" {
		t.Fatalf("默认 type 应当是 message，得到 %q", loaded.Events[0].Type)
	}
	if loaded.Header.Provider != "deepseek" || loaded.Header.Model != "flash" {
		t.Fatalf("头里的 provider/model 不对：%+v", loaded.Header)
	}
}

func TestListAndSummarize(t *testing.T) {
	home(t)
	session, err := Open(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Append(
		Event{Role: "user", Content: "问"},
		Event{Role: "assistant", Content: "答", Input: 100, Cached: 40, Output: 20, TTFTMs: 300, Ms: 900},
	); err != nil {
		t.Fatal(err)
	}
	sessions, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 1 {
		t.Fatalf("列出 %d 段", len(sessions))
	}
	summary := Summarize(sessions[0])
	if summary.Turns != 1 || summary.Input != 100 || summary.Cached != 40 || summary.Output != 20 {
		t.Fatalf("汇总不对：%+v", summary)
	}
	if summary.AvgTTFT() != 300*time.Millisecond || summary.AvgMs() != 900*time.Millisecond {
		t.Fatalf("平均耗时不对：%v %v", summary.AvgTTFT(), summary.AvgMs())
	}
}

func TestIDsAreUniqueAcrossProjects(t *testing.T) {
	home(t)
	for _, cwd := range []string{`/work/a`, `/work/b`, `/work/c`} {
		session, err := Open(cwd, "deepseek", "flash")
		if err != nil {
			t.Fatal(err)
		}
		if err := session.Append(Event{Role: "user", Content: "问"}); err != nil {
			t.Fatal(err)
		}
	}
	sessions, err := List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 3 {
		t.Fatalf("应当有 3 段，得到 %d", len(sessions))
	}
	seen := map[string]bool{}
	for _, session := range sessions {
		if seen[session.ID()] {
			t.Fatalf("会话名重复：%s", session.ID())
		}
		seen[session.ID()] = true
	}
}

func TestBrokenHeaderIsReported(t *testing.T) {
	home(t)
	dir := filepath.Join(Home(), "sessions", ProjectKey(`/work/a`))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "s1.jsonl")
	if err := os.WriteFile(path, []byte("{not json\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Load("s1"); err == nil {
		t.Fatal("坏掉的文件头应当报错")
	}
}

func TestRoot(t *testing.T) {
	dir := t.TempDir()
	child := filepath.Join(dir, "a", "b")
	if err := os.MkdirAll(child, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := Root(child); got != child {
		t.Fatalf("没有 .env 时应当返回原目录，得到 %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("X=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Root(child); got != dir {
		t.Fatalf("应当找到带 .env 的根 %q，得到 %q", dir, got)
	}
}
