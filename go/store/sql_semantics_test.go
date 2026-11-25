package store

import (
	"strings"
	"testing"
)

func insertSession(t *testing.T, st *Store, id, provider, model string) {
	t.Helper()
	if _, err := st.db.Exec(st.q(sqlInsertSession),
		id, provider, model, "p", "/w", 1, 1); err != nil {
		t.Fatalf("insert %q: %v", id, err)
	}
}

func TestIDComparisonIsCaseSensitive(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	insertSession(t, st, "S1", "deepseek", "a")
	insertSession(t, st, "s1", "deepseek", "b")

	upper, err := st.Load("S1")
	if err != nil {
		t.Fatalf("S1 is gone: %v", err)
	}
	lower, err := st.Load("s1")
	if err != nil {
		t.Fatalf("s1 is gone: %v", err)
	}
	if upper.Header.Model == lower.Header.Model {
		t.Fatalf("S1 and s1 were treated as the same row: model=%s", upper.Header.Model)
	}
}

func TestTextKeyHasNoPrefixLength(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	long := strings.Repeat("session-", 60)
	insertSession(t, st, long, "deepseek", "long")
	other := long + "-x"
	insertSession(t, st, other, "deepseek", "longer")

	if _, err := st.Load(long); err != nil {
		t.Fatalf("long primary key cannot be read back: %v", err)
	}
	if _, err := st.Load(other); err != nil {
		t.Fatalf("long primary key with a different suffix cannot be read back: %v", err)
	}
}

func TestIntegersAreExact(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	want := int64(1)<<53 + 1
	session, err := st.Resume("/w", "deepseek", "exact")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Append(Event{Type: "message", Role: "assistant", Time: want, Output: 3}); err != nil {
		t.Fatal(err)
	}

	again, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	events := again.Messages()
	if len(events) != 1 {
		t.Fatalf("read %d events", len(events))
	}
	if events[0].Time != want {
		t.Fatalf("timestamp was changed: stored %d, read %d", want, events[0].Time)
	}
}

func TestTextSurvivesExactly(t *testing.T) {
	st := openTest(t)
	defer st.Close()

	tricky := "café\nemoji 🙂\nbackslash \\ quotes \" ' tab\t NUL:\x00 end\n" + strings.Repeat("é", 40000)

	session, err := st.Resume("/w", "deepseek", "bytes")
	if err != nil {
		t.Fatal(err)
	}
	if err := session.Append(Event{Type: "message", Role: "user", Content: tricky}); err != nil {
		t.Fatal(err)
	}

	again, err := st.Load(session.ID())
	if err != nil {
		t.Fatal(err)
	}
	events := again.Messages()
	if len(events) != 1 {
		t.Fatalf("read %d events", len(events))
	}
	if events[0].Content != tricky {
		t.Fatalf("content was changed: stored %d bytes, read %d bytes", len(tricky), len(events[0].Content))
	}
}
