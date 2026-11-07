package main

import (
	"fmt"
	"strings"
)

// Editing: pure functions. They never touch the world; they take the text that
// was read and return the whole new text, or an error. Writing back goes through
// the same capability path as `write`, so there is no half-written file.
//
// Three shapes, all ported from the Python kernel's editing.py:
//
//	1 string replace   edit <path> "<old>" "<new>"        old must be unique
//	2 insert line      insert <path> <line> "<text>"      new line becomes <line>
//	3 line span        edit <path> <line> <to> "<text>"   inclusive, 1-based
//
// Three rules they share:
//
//   - Lines are 1-based everywhere. There is exactly one line numbering in the
//     system, and `read`'s offset uses it too.
//   - Line endings are stored as LF. Every editing entry point normalises first,
//     so the same content cannot become a second blob just because it arrived
//     with CRLF.
//   - When it cannot be done, it is an error with a stable code. Nothing is
//     guessed, and nothing degrades into "close enough".

// EditError is a refused change: nothing happened. Code is the machine-readable
// reason, for the API and for audit.
type EditError struct {
	Code    string
	Message string
}

func (e EditError) Error() string { return e.Code + ": " + e.Message }

const (
	EditEmptyOldString   = "edit_empty_old_string"
	EditNoMatch          = "edit_no_match"
	EditNotUnique        = "edit_not_unique"
	EditLineReversed     = "edit_line_reversed"
	EditLineOutOfRange   = "edit_line_out_of_range"
	InsertNeedsOneLine   = "insert_needs_single_line"
	InsertLineOutOfRange = "line_out_of_range"
)

func editErr(code, format string, args ...any) error {
	return EditError{Code: code, Message: fmt.Sprintf(format, args...)}
}

// NormalizeNewlines turns CRLF and bare CR into LF. Non-UTF-8 bytes are left
// alone: normalisation is idempotent and at worst collapses paired CRLF for
// binary content, changing nothing else.
//
// The order is the rule: collapse CRLF first, then bare CR. The other way round
// turns one CRLF into two LFs.
func NormalizeNewlines(data []byte) []byte {
	out := make([]byte, 0, len(data))
	for i := 0; i < len(data); i++ {
		if data[i] != '\r' {
			out = append(out, data[i])
			continue
		}
		if i+1 < len(data) && data[i+1] == '\n' {
			i++
		}
		out = append(out, '\n')
	}
	return out
}

// SplitLines splits on LF and keeps the line contents. "a\nb\n" is three lines:
// ["a", "b", ""] — the trailing newline leaves a final empty line, matching the
// line numbers an editor shows. Empty text has no lines at all, which is why
// every line number is out of range on an empty file and only `insert 1` can
// put the first line in.
func SplitLines(text string) []string {
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

// ApplyEdit applies one `edit` request to a text.
func ApplyEdit(before string, r Request) (string, error) {
	if r.Has("line") {
		start, err := LineNumber(r.Get("line"), "edit line")
		if err != nil {
			return "", editErr(EditLineOutOfRange, "%v", err)
		}
		end, err := LineNumber(r.Get("to"), "edit to")
		if err != nil {
			return "", editErr(EditLineOutOfRange, "%v", err)
		}
		return replaceSpan(before, start, end, r.Get("data"))
	}

	replaceAll := false
	if r.Has("replace_all") {
		value, err := Flag(map[string]string{"replace_all": r.Get("replace_all")}, "replace_all", false)
		if err != nil {
			return "", err
		}
		replaceAll = value
	}
	return ReplaceText(before, r.Get("old_string"), r.Get("new_string"), replaceAll)
}

// ReplaceText is shape 1. old_string must be unique unless replaceAll is set.
// There is no fuzzy matching: that turns one exact-match problem into two
// partial-match problems.
func ReplaceText(text, old, replacement string, replaceAll bool) (string, error) {
	if old == "" {
		return "", editErr(EditEmptyOldString, "old_string must not be empty")
	}
	count := strings.Count(text, old)
	switch {
	case count == 0:
		return "", editErr(EditNoMatch,
			"%q does not occur; read it again, or check the whitespace inside the line", clip(old))
	case count > 1 && !replaceAll:
		return "", editErr(EditNotUnique,
			"%q occurs %d times (%s); add context to make it unique, or pass @replace_all=true",
			clip(old), count, positions(text, old))
	}
	if old == replacement {
		return text, nil
	}
	if replaceAll {
		return strings.ReplaceAll(text, old, replacement), nil
	}
	return strings.Replace(text, old, replacement, 1), nil
}

// replaceSpan is shape 3. An empty body deletes the span; it does not leave an
// empty line behind, because then "delete a line" would have no spelling and a
// replay would change more than the original did.
func replaceSpan(before string, start, end int, data string) (string, error) {
	if start > end {
		return "", editErr(EditLineReversed, "line=%d is greater than to=%d; write them in order", start, end)
	}
	if start < 1 || end < 1 {
		return "", editErr(EditLineOutOfRange, "lines start at 1 (line=%d, to=%d)", start, end)
	}
	lines := SplitLines(before)
	if end > len(lines) {
		if len(lines) == 0 {
			return "", editErr(EditLineOutOfRange,
				"to=%d is out of range; an empty file has no lines — use insert <path> 1 \"...\"", end)
		}
		return "", editErr(EditLineOutOfRange, "to=%d is out of range; valid range is 1..%d", end, len(lines))
	}
	var replacement []string
	if data != "" {
		replacement = strings.Split(data, "\n")
	}
	out := make([]string, 0, len(lines)-(end-start+1)+len(replacement))
	out = append(out, lines[:start-1]...)
	out = append(out, replacement...)
	out = append(out, lines[end:]...)
	return strings.Join(out, "\n"), nil
}

// InsertLine is shape 2: the new line becomes line `line`, so line=1 puts it at
// the head and everything at or after that shifts down. The valid range is
// 1..len+1. The body must be a single line; multi-line insertion is shape 3.
func InsertLine(before string, line int, text string) (string, error) {
	if strings.ContainsAny(text, "\r\n") {
		return "", editErr(InsertNeedsOneLine,
			"insert adds one line; for several lines use edit <path> <line> <to> \"<text>\"")
	}
	lines := SplitLines(before)
	if line < 1 || line > len(lines)+1 {
		return "", editErr(InsertLineOutOfRange,
			"insert line=%d is out of range; valid range is 1..%d (lines are 1-based)", line, len(lines)+1)
	}
	out := make([]string, 0, len(lines)+1)
	out = append(out, lines[:line-1]...)
	out = append(out, text)
	out = append(out, lines[line-1:]...)
	return strings.Join(out, "\n"), nil
}

// clip flattens and shortens a value for an error message.
func clip(value string) string {
	flat := strings.ReplaceAll(value, "\n", "\\n")
	if len(flat) <= 40 {
		return flat
	}
	return flat[:39] + "…"
}

// positions names the first few match positions by line, so a not-unique error
// tells the caller where to look.
func positions(text, needle string) string {
	var found []string
	index := 0
	for len(found) < 3 {
		hit := strings.Index(text[index:], needle)
		if hit < 0 {
			break
		}
		line := strings.Count(text[:index+hit], "\n") + 1
		found = append(found, fmt.Sprintf("line %d", line))
		index += hit + 1
	}
	return strings.Join(found, ", ")
}
