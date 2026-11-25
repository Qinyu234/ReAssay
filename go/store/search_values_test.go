package store

import (
	"strings"
	"testing"
)

func TestSearchTextDecodesEscapedValues(t *testing.T) {
	raw := []byte(`{"content":"CAF\u00c9 <tag> \\ path\nnext \ud83d\ude42",` +
		`"nested":{"value":"deep needle"}}`)
	text := searchText(raw)

	for _, want := range []string{"café", "<tag>", `\ path`, "next", "🙂", "deep needle"} {
		if !strings.Contains(text, want) {
			t.Fatalf("decoded search text does not contain %q: %q", want, text)
		}
	}
}

func TestSearchTextOmitsObjectKeysAndJSONEscapes(t *testing.T) {
	raw := []byte(`{"key_needle":"plain","nested":{"escape_needle":"ordinary"},"value":"\u003c"}`)
	text := searchText(raw)

	for _, unwanted := range []string{"key_needle", "escape_needle", `\u003c`, `"value"`, `{"`} {
		if strings.Contains(text, unwanted) {
			t.Fatalf("search text contains JSON key or escape %q: %q", unwanted, text)
		}
	}
	if !strings.Contains(text, "<") {
		t.Fatalf("decoded angle bracket is missing: %q", text)
	}
}

func TestSearchFindsDecodedContent(t *testing.T) {
	st := openTest(t)
	defer closeStore(t, st)
	session := createSession(t, st)
	mustAppend(t, session, Event{Role: "user", Content: "CAFÉ < tag \\ path\nnext 🙂"})

	for _, query := range []string{"café", "< tag", `\ path`, "next", "🙂"} {
		assertSearchSet(t, searchSessions(t, st, query, 10), []string{session.ID()})
	}
}
