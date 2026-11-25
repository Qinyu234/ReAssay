package store

import (
	"path/filepath"
	"testing"
)

func openTest(t *testing.T) *Store {
	t.Helper()
	return openSQLite(t)
}

func openSQLite(t *testing.T) *Store {
	t.Helper()
	return openAt(t, filepath.Join(t.TempDir(), "test.db"))
}

func openAt(t *testing.T, path string) *Store {
	t.Helper()
	if !filepath.IsAbs(path) {
		t.Fatalf("the test database requires an absolute path: %s", path)
	}
	st, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	return st
}

func closeStore(t *testing.T, st *Store) {
	t.Helper()
	if err := st.Close(); err != nil {
		t.Error(err)
	}
}

func closeStores(t *testing.T, stores []*Store) {
	t.Helper()
	for _, st := range stores {
		closeStore(t, st)
	}
}

func createSession(t *testing.T, st *Store) *Session {
	t.Helper()
	session, err := st.Create(`/work/a`, "deepseek", "flash")
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func createChild(t *testing.T, st *Store, parent *Session) *Session {
	t.Helper()
	header := parent.Header
	child, err := st.CreateChild(header.Cwd, header.Provider, header.Model, parent.ID(), header.Depth+1)
	if err != nil {
		t.Fatal(err)
	}
	return child
}

func createLineage(t *testing.T, st *Store) (*Session, *Session, *Session) {
	t.Helper()
	root := createSession(t, st)
	child := createChild(t, st, root)
	grandchild := createChild(t, st, child)
	return root, child, grandchild
}

func mustAppend(t *testing.T, session *Session, events ...Event) {
	t.Helper()
	if err := session.Append(events...); err != nil {
		t.Fatal(err)
	}
}

func mustKill(t *testing.T, session *Session, reason string) {
	t.Helper()
	if err := session.Kill(reason); err != nil {
		t.Fatal(err)
	}
}

func loadSession(t *testing.T, st *Store, id string) *Session {
	t.Helper()
	session, err := st.Load(id)
	if err != nil {
		t.Fatal(err)
	}
	return session
}

func listSessions(t *testing.T, st *Store) []*Session {
	t.Helper()
	sessions, err := st.List()
	if err != nil {
		t.Fatal(err)
	}
	return sessions
}

func searchSessions(t *testing.T, st *Store, query string, limit int) []*Session {
	t.Helper()
	sessions, err := st.Search(query, limit)
	if err != nil {
		t.Fatal(err)
	}
	return sessions
}
