package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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

func TestSessionCreateAlwaysFresh(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	first, err := st.Create(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	second, err := st.Create(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if first.ID() == second.ID() {
		t.Fatalf("同一个组合不应复用会话：%s", first.ID())
	}
	if first.ID() != "s1" || second.ID() != "s2" {
		t.Fatalf("ID 分配不对：%q %q", first.ID(), second.ID())
	}
	for _, session := range []*Session{first, second} {
		if session.Header.Type != "session" || session.Header.Version != version ||
			session.Header.Project != ProjectKey(`/work/a`) || session.Header.Cwd != `/work/a` ||
			session.Header.Provider != "deepseek" || session.Header.Model != "flash" ||
			session.Header.CreatedAt == 0 {
			t.Fatalf("会话头不对：%+v", session.Header)
		}
	}
	sessions, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Fatalf("库里有 %d 段会话，want 2", len(sessions))
	}
	for _, id := range []string{first.ID(), second.ID()} {
		if _, err := st.Load(id); err != nil {
			t.Fatalf("会话 %s 没落库：%v", id, err)
		}
	}
}

func TestSessionCreateValidatesProviderAndModel(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	cases := []struct {
		name     string
		provider string
		model    string
	}{
		{"空 provider", "", "flash"},
		{"空白 provider", "  ", "flash"},
		{"空 model", "deepseek", ""},
		{"空白 model", "deepseek", "\t"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := st.Create(`/work/a`, tc.provider, tc.model)
			if err == nil || !strings.Contains(err.Error(), "不能为空") {
				t.Fatalf("error = %v，want 中文非空错误", err)
			}
		})
	}
	sessions, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 0 {
		t.Fatalf("非法 Create 建出了 %d 段会话", len(sessions))
	}
}

func TestSessionKillAppendsSingleEvent(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	session, err := st.Create(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if session.Killed() {
		t.Fatal("新会话不该已终止")
	}
	if err := session.Kill("用户取消"); err != nil {
		t.Fatal(err)
	}
	if !session.Killed() {
		t.Fatal("Kill 之后 Killed 应为 true")
	}
	if len(session.Events) != 1 {
		t.Fatalf("内存里有 %d 条事件，want 1", len(session.Events))
	}
	event := session.Events[0]
	if event.Type != "kill" || event.Dir != "out" || event.Content != "用户取消" ||
		event.Seq != 0 || event.Time == 0 {
		t.Fatalf("kill 事件不对：%+v", event)
	}

	loaded, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Killed() || len(loaded.Events) != 1 || loaded.Events[0].Content != "用户取消" {
		t.Fatalf("从库里读回的事件不对：%+v", loaded.Events)
	}

	if err := session.Kill("再次取消"); !errors.Is(err, ErrKilled) {
		t.Fatalf("第二次 Kill error = %v，want ErrKilled", err)
	}
	loaded, err = st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 1 {
		t.Fatalf("第二次 Kill 追加了事件：%d 条", len(loaded.Events))
	}
}

func TestSessionAppendAfterKillRejected(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	session, err := st.Create(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	stale, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Kill("终止"); err != nil {
		t.Fatal(err)
	}

	if err := st.Append(session, Event{Role: "user", Content: "继续"}); !errors.Is(err, ErrKilled) {
		t.Fatalf("已终止会话的 Store.Append error = %v，want ErrKilled", err)
	}
	if err := stale.Append(Event{Role: "user", Content: "另一连接"}); !errors.Is(err, ErrKilled) {
		t.Fatalf("旧句柄 Append error = %v，want ErrKilled", err)
	}
	if err := stale.Kill("另一连接终止"); !errors.Is(err, ErrKilled) {
		t.Fatalf("旧句柄 Kill error = %v，want ErrKilled", err)
	}

	loaded, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 1 || loaded.Events[0].Type != "kill" {
		t.Fatalf("终止后仍写入了事件：%+v", loaded.Events)
	}
}

func TestSessionKillOnLoadedSession(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	created, err := st.Create(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := created.Append(Event{Role: "user", Content: "问"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := st.Load(created.ID())
	if err != nil {
		t.Fatal(err)
	}
	if err := loaded.Kill("磁盘会话终止"); err != nil {
		t.Fatal(err)
	}
	if !loaded.Killed() {
		t.Fatal("磁盘会话 Kill 之后 Killed 应为 true")
	}
	again, err := st.Load(created.ID())
	if err != nil {
		t.Fatal(err)
	}
	if !again.Killed() || len(again.Events) != 2 || again.Events[1].Type != "kill" {
		t.Fatalf("磁盘会话终止后读回不对：%+v", again.Events)
	}
}
