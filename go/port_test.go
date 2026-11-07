package main

import (
	"strings"
	"testing"
)

// Ported contracts for the parts of the Python and TS trees that the Go side
// was missing: line-ending normalisation and the three edit shapes.

func TestNormalizeNewlines(t *testing.T) {
	cases := []struct{ in, want string }{
		{"a\r\nb\r\n", "a\nb\n"},
		{"a\rb\r", "a\nb\n"},
		{"a\r\n\nb", "a\n\nb"},
		{"plain\n", "plain\n"},
		{"", ""},
	}
	for _, tc := range cases {
		if got := string(NormalizeNewlines([]byte(tc.in))); got != tc.want {
			t.Fatalf("normalize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
	// Order matters: collapsing bare CR first would turn one CRLF into two LFs.
	if got := string(NormalizeNewlines([]byte("x\r\ny"))); got != "x\ny" {
		t.Fatalf("CRLF must collapse to one LF, got %q", got)
	}
	// Idempotent, so normalising twice cannot keep changing the content.
	once := NormalizeNewlines([]byte("a\r\nb\rc"))
	if again := string(NormalizeNewlines(once)); again != string(once) {
		t.Fatalf("normalisation must be idempotent, %q -> %q", once, again)
	}
}

func TestSplitLinesMatchesTheEditor(t *testing.T) {
	// The trailing newline leaves a final empty line, and empty text has none.
	if got := SplitLines("a\nb\n"); len(got) != 3 || got[2] != "" {
		t.Fatalf("a trailing newline must leave a final empty line, got %v", got)
	}
	if got := SplitLines(""); len(got) != 0 {
		t.Fatalf("empty text must have no lines, got %v", got)
	}
	if got := SplitLines("single"); len(got) != 1 {
		t.Fatalf("one line must be one line, got %v", got)
	}
}

func TestEditShapeOneRejectsWhatItCannotDo(t *testing.T) {
	if _, err := ReplaceText("abc", "", "x", false); !isEditCode(err, EditEmptyOldString) {
		t.Fatalf("an empty old_string must be refused, got %v", err)
	}
	if _, err := ReplaceText("abc", "zz", "x", false); !isEditCode(err, EditNoMatch) {
		t.Fatalf("a missing match must be refused, got %v", err)
	}
	if _, err := ReplaceText("aa", "a", "x", false); !isEditCode(err, EditNotUnique) {
		t.Fatalf("an ambiguous match must be refused, got %v", err)
	}
	// The message has to say where, or the caller has to search by hand.
	_, err := ReplaceText("a\nb\na\n", "a", "x", false)
	if err == nil || !strings.Contains(err.Error(), "line 1") {
		t.Fatalf("a not-unique error must name the positions, got %v", err)
	}

	if got, err := ReplaceText("aa", "a", "x", true); err != nil || got != "xx" {
		t.Fatalf("replace_all must replace every match, got %q / %v", got, err)
	}
	// Same value in, same value out: the caller records no change.
	if got, err := ReplaceText("same", "same", "same", false); err != nil || got != "same" {
		t.Fatalf("replacing with the same value must be a no-op, got %q / %v", got, err)
	}
}

func TestEditShapeTwoInsertsOneLine(t *testing.T) {
	if _, err := InsertLine("a\n", 1, "x\ny"); !isEditCode(err, InsertNeedsOneLine) {
		t.Fatalf("insert must refuse a multi-line body, got %v", err)
	}
	if _, err := InsertLine("a\n", 9, "x"); !isEditCode(err, InsertLineOutOfRange) {
		t.Fatalf("insert past the end must be refused, got %v", err)
	}
	// line=1 is the head; line=len+1 appends.
	if got, err := InsertLine("a\nb\n", 1, "x"); err != nil || got != "x\na\nb\n" {
		t.Fatalf("insert at 1 must put the line first, got %q / %v", got, err)
	}
	if got, err := InsertLine("a\n", 3, "x"); err != nil || got != "a\n\nx" {
		t.Fatalf("insert at len+1 must append, got %q / %v", got, err)
	}
	// An empty file has no lines, so only insert 1 works.
	if _, err := InsertLine("", 2, "x"); !isEditCode(err, InsertLineOutOfRange) {
		t.Fatalf("an empty file only accepts insert 1, got %v", err)
	}
	if got, err := InsertLine("", 1, "first"); err != nil || got != "first" {
		t.Fatalf("insert 1 must write the first line, got %q / %v", got, err)
	}
}

func TestEditShapeThreeSpans(t *testing.T) {
	if _, err := replaceSpan("a\nb\n", 3, 2, "x"); !isEditCode(err, EditLineReversed) {
		t.Fatalf("a reversed span must be refused, got %v", err)
	}
	if _, err := replaceSpan("a\nb\n", 1, 9, "x"); !isEditCode(err, EditLineOutOfRange) {
		t.Fatalf("a span past the end must be refused, got %v", err)
	}
	// An empty body deletes the span; it must not leave an empty line, or a
	// replay would change more than the original did.
	got, err := replaceSpan("a\nb\nc\n", 2, 2, "")
	if err != nil || got != "a\nc\n" {
		t.Fatalf("an empty body must delete the line, got %q / %v", got, err)
	}
	// A span can change the line count.
	// The trailing empty line is content, so it survives the replacement.
	got, err = replaceSpan("a\nb\nc\n", 2, 3, "x\ny\nz")
	if err != nil || got != "a\nx\ny\nz\n" {
		t.Fatalf("a span must replace with any number of lines, got %q / %v", got, err)
	}
}

func isEditCode(err error, code string) bool {
	edit, ok := err.(EditError)
	return ok && edit.Code == code
}
