package store

import (
	"strconv"
	"testing"
)

func TestSearchFindsExactIntegerAboveFloat53(t *testing.T) {
	st := openTest(t)
	defer closeStore(t, st)
	session := createSession(t, st)
	want := int64(1)<<53 + 1
	mustAppend(t, session, Event{Role: "user", Content: "integer", Time: want, FsSeq: want + 2})

	assertSearchSet(t, searchSessions(t, st, strconv.FormatInt(want, 10), 10), []string{session.ID()})
	rounded := strconv.FormatInt(int64(1)<<53, 10)
	assertSearchSet(t, searchSessions(t, st, rounded, 10), nil)
}

func TestSearchTextPreservesArbitraryPrecisionInteger(t *testing.T) {
	cases := []struct {
		raw  string
		want string
	}{
		{`{"value":900719925474099312345678901234567890}`, "900719925474099312345678901234567890"},
		{`{"value":9.007199254740993e15}`, "9.007199254740993e15"},
	}
	for _, tc := range cases {
		if got := searchText([]byte(tc.raw)); got != tc.want {
			t.Fatalf("searchText(%s) = %q, want %q", tc.raw, got, tc.want)
		}
	}
}
