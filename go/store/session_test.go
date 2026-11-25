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
		t.Fatalf("should return the original directory when there is no .env, got %q", got)
	}
	if err := os.WriteFile(filepath.Join(dir, ".env"), []byte("X=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Root(child); got != dir {
		t.Fatalf("should find the root containing .env at %q, got %q", dir, got)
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
		t.Fatalf("the same combination should not reuse a session: %s", first.ID())
	}
	if first.ID() != "s1" || second.ID() != "s2" {
		t.Fatalf("ID assignment is wrong: %q %q", first.ID(), second.ID())
	}
	for _, session := range []*Session{first, second} {
		if session.Header.Type != "session" || session.Header.Version != version ||
			session.Header.Project != ProjectKey(`/work/a`) || session.Header.Cwd != `/work/a` ||
			session.Header.Provider != "deepseek" || session.Header.Model != "flash" ||
			session.Header.CreatedAt == 0 {
			t.Fatalf("session header is wrong: %+v", session.Header)
		}
	}
	sessions, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 2 {
		t.Fatalf("database has %d sessions, want 2", len(sessions))
	}
	for _, id := range []string{first.ID(), second.ID()} {
		if _, err := st.Load(id); err != nil {
			t.Fatalf("session %s was not persisted: %v", id, err)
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
		{"empty provider", "", "flash"},
		{"blank provider", "  ", "flash"},
		{"empty model", "deepseek", ""},
		{"blank model", "deepseek", "\t"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := st.Create(`/work/a`, tc.provider, tc.model)
			if err == nil || !strings.Contains(err.Error(), "must not be empty") {
				t.Fatalf("error = %v，want non-empty validation error", err)
			}
		})
	}
	sessions, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	if len(sessions) != 0 {
		t.Fatalf("an invalid Create produced %d sessions", len(sessions))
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
		t.Fatal("a new session should not be killed")
	}
	if err := session.Kill("user cancelled"); err != nil {
		t.Fatal(err)
	}
	if !session.Killed() {
		t.Fatal("Killed should be true after Kill")
	}
	if len(session.Events) != 1 {
		t.Fatalf("in-memory record count is %d, want 1", len(session.Events))
	}
	event := session.Events[0]
	if event.Type != "kill" || event.Dir != "out" || event.Content != "user cancelled" ||
		event.Seq != 0 || event.Time == 0 {
		t.Fatalf("kill event is wrong: %+v", event)
	}

	loaded, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if !loaded.Killed() || len(loaded.Events) != 1 || loaded.Events[0].Content != "user cancelled" {
		t.Fatalf("events read back from the database are wrong: %+v", loaded.Events)
	}

	if err := session.Kill("cancel again"); !errors.Is(err, ErrKilled) {
		t.Fatalf("second Kill returned error = %v, want ErrKilled", err)
	}
	loaded, err = st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 1 {
		t.Fatalf("the second Kill appended events: %d", len(loaded.Events))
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
	if err := session.Kill("kill"); err != nil {
		t.Fatal(err)
	}

	if err := st.Append(session, Event{Role: "user", Content: "continue"}); !errors.Is(err, ErrKilled) {
		t.Fatalf("Store.Append on a killed session returned error = %v, want ErrKilled", err)
	}
	if err := stale.Append(Event{Role: "user", Content: "another connection"}); !errors.Is(err, ErrKilled) {
		t.Fatalf("Append via the stale handle returned error = %v, want ErrKilled", err)
	}
	if err := stale.Kill("another connection kills"); !errors.Is(err, ErrKilled) {
		t.Fatalf("Kill via the stale handle returned error = %v, want ErrKilled", err)
	}

	loaded, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.Events) != 1 || loaded.Events[0].Type != "kill" {
		t.Fatalf("events were still written after kill: %+v", loaded.Events)
	}
}

func TestSessionKillOnLoadedSession(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	created, err := st.Create(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	if err := created.Append(Event{Role: "user", Content: "ask"}); err != nil {
		t.Fatal(err)
	}
	loaded, err := st.Load(created.ID())
	if err != nil {
		t.Fatal(err)
	}
	if err := loaded.Kill("disk session killed"); err != nil {
		t.Fatal(err)
	}
	if !loaded.Killed() {
		t.Fatal("Killed should be true after killing the disk session")
	}
	again, err := st.Load(created.ID())
	if err != nil {
		t.Fatal(err)
	}
	if !again.Killed() || len(again.Events) != 2 || again.Events[1].Type != "kill" {
		t.Fatalf("reading back after killing the disk session is wrong: %+v", again.Events)
	}
}
