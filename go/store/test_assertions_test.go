package store

import (
	"reflect"
	"sort"
	"strings"
	"testing"
)

func sessionIDs(sessions []*Session) []string {
	ids := make([]string, 0, len(sessions))
	for _, session := range sessions {
		ids = append(ids, session.ID())
	}
	return ids
}

func assertIDs(t *testing.T, sessions []*Session, want ...string) {
	t.Helper()
	if got := sessionIDs(sessions); !reflect.DeepEqual(got, want) {
		t.Fatalf("session IDs = %v, want %v", got, want)
	}
}

func assertSearchSet(t *testing.T, sessions []*Session, want []string) {
	t.Helper()
	got := sessionIDs(sessions)
	sort.Strings(got)
	sort.Strings(want)
	assertIDs(t, sessions, got...)
}

func assertSessionCount(t *testing.T, sessions []*Session, want int) {
	t.Helper()
	if len(sessions) != want {
		t.Fatalf("session count = %d, want %d", len(sessions), want)
	}
}

func assertEventCount(t *testing.T, events []Event, want int) {
	t.Helper()
	if len(events) != want {
		t.Fatalf("event count = %d, want %d", len(events), want)
	}
}

func assertEventContent(t *testing.T, event Event, want string) {
	t.Helper()
	if event.Content != want {
		t.Fatalf("event content = %q, want %q", event.Content, want)
	}
}

func assertEventType(t *testing.T, event Event, want string) {
	t.Helper()
	if event.Type != want {
		t.Fatalf("event type = %q, want %q", event.Type, want)
	}
}

func assertEventSequences(t *testing.T, events []Event, want ...int64) {
	t.Helper()
	assertEventCount(t, events, len(want))
	for index, event := range events {
		if event.Seq != want[index] {
			t.Fatalf("event %d sequence = %d, want %d", index, event.Seq, want[index])
		}
	}
}

func clearEventTimes(events []Event) {
	for index := range events {
		events[index].Time = 0
	}
}

func assertEventsEqual(t *testing.T, got, want []Event) {
	t.Helper()
	assertEventCount(t, got, len(want))
	for index := range want {
		if !reflect.DeepEqual(got[index], want[index]) {
			t.Fatalf("event %d = %+v, want %+v", index, got[index], want[index])
		}
	}
}

func eventPayload(t *testing.T, st *Store, session *Session, seq int64) string {
	t.Helper()
	var payload string
	query := st.q("select payload from events where session_id = ? and seq = ?")
	if err := st.db.QueryRow(query, session.ID(), seq).Scan(&payload); err != nil {
		t.Fatal(err)
	}
	return payload
}

func assertPayloadContains(t *testing.T, payload string, want ...string) {
	t.Helper()
	for _, key := range want {
		if !strings.Contains(payload, key) {
			t.Fatalf("payload does not contain %q: %s", key, payload)
		}
	}
}
