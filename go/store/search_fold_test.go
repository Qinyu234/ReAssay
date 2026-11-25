package store

import "testing"

func TestSearchFoldsSharpS(t *testing.T) {
	st := openTest(t)
	defer closeStore(t, st)
	session := createSession(t, st)
	mustAppend(t, session, Event{Role: "user", Content: "Straße"})

	for _, query := range []string{"Straße", "STRASSE", "strasse"} {
		assertSearchSet(t, searchSessions(t, st, query, 10), []string{session.ID()})
	}
}

func TestSearchFoldsGreekSigmaVariants(t *testing.T) {
	st := openTest(t)
	defer closeStore(t, st)
	session := createSession(t, st)
	mustAppend(t, session, Event{Role: "user", Content: "Σίσυφος ΟΣ"})

	queries := []string{"Σ", "σ", "ς", "σίσυφος", "ΣΊΣΥΦΟΣ", "ΟΣ", "οσ"}
	for _, query := range queries {
		assertSearchSet(t, searchSessions(t, st, query, 10), []string{session.ID()})
	}
}

func TestFoldTextUsesFullUnicodeCaseFolding(t *testing.T) {
	cases := []struct {
		input string
		want  string
	}{
		{"Straße", "strasse"},
		{"STRASSE", "strasse"},
		{"Σ", "σ"},
		{"σ", "σ"},
		{"ς", "σ"},
		{"İ", "i\u0307"},
		{"K", "k"},
		{"ﬃ", "ffi"},
	}
	for _, tc := range cases {
		if got := foldText(tc.input); got != tc.want {
			t.Fatalf("foldText(%q) = %q, want %q", tc.input, got, tc.want)
		}
	}
}
