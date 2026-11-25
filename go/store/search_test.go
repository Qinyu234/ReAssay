package store

import "testing"

func TestSearchMatchesEventContent(t *testing.T) {
	st := openTest(t)
	defer closeStore(t, st)
	first := createSession(t, st)
	mustAppend(t, first, Event{Role: "user", Content: "repair the reversible scheduler"})
	second := createSession(t, st)
	mustAppend(t, second, Event{Role: "user", Content: "unrelated content"})

	for _, query := range []string{"reversible", "scheduler"} {
		assertSearchSet(t, searchSessions(t, st, query, 10), []string{first.ID()})
	}
}

func TestSearchMatchesProjectAndWorkingDirectory(t *testing.T) {
	st := openTest(t)
	defer closeStore(t, st)
	session, err := st.Create("/work/alpha", "provider", "model")
	if err != nil {
		t.Fatal(err)
	}

	for _, query := range []string{"alpha", ProjectKey("/work/alpha")} {
		assertSearchSet(t, searchSessions(t, st, query, 10), []string{session.ID()})
	}
}
