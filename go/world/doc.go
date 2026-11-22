package world

import (
	"errors"
	"strings"
	"unicode/utf8"
)

var (
	errNotUTF8       = errors.New("edit needs utf-8 content")
	errRangeBounds   = errors.New("line range out of bounds (lines are 1-based)")
	errInsertAnchor  = errors.New("insert anchor out of bounds")
	errBlockNewline  = errors.New("line block must end with a newline")
	errAnchorMarker  = errors.New("bad anchor marker")
	errAnchorOneLine = errors.New("an anchor is one line")
	errAmbiguous     = errors.New("ambiguous anchor: the same lines occur more than once")
	errGoneReplaced  = errors.New("the lines this instruction replaced are gone from the file")
	errGoneAnchor    = errors.New("the line this instruction hung on is gone from the file")
)

type Doc struct {
	Lines           []string
	TrailingNewline bool
}

func ParseDoc(prior []byte) (Doc, error) {
	text := string(prior)
	if !utf8Valid(text) {
		return Doc{}, errNotUTF8
	}
	if text == "" {
		return Doc{Lines: nil, TrailingNewline: true}, nil
	}
	trailing := strings.HasSuffix(text, "\n")
	lines := strings.Split(text, "\n")
	if trailing {
		lines = lines[:len(lines)-1]
	}
	return Doc{Lines: lines, TrailingNewline: trailing}, nil
}

func (d Doc) Render() []byte {
	if len(d.Lines) == 0 {
		return nil
	}
	out := strings.Join(d.Lines, "\n")
	if d.TrailingNewline {
		out += "\n"
	}
	return []byte(out)
}

func (d Doc) Count() uint64 { return uint64(len(d.Lines)) }

func (d Doc) Range(from, to uint64) ([]byte, error) {
	if err := d.check(from, to); err != nil {
		return nil, err
	}
	return []byte(strings.Join(d.Lines[from-1:to], "\n")), nil
}

func (d Doc) check(from, to uint64) error {
	if from == 0 || to < from || to > d.Count() {
		return errRangeBounds
	}
	return nil
}

func (d Doc) Splice(from, to uint64, replacement []string) (Doc, error) {
	if err := d.check(from, to); err != nil {
		return Doc{}, err
	}
	lines := make([]string, 0, len(d.Lines))
	lines = append(lines, d.Lines[:from-1]...)
	lines = append(lines, replacement...)
	lines = append(lines, d.Lines[to:]...)
	return Doc{Lines: lines, TrailingNewline: d.TrailingNewline}, nil
}

func (d Doc) Insert(after uint64, insertion []string) (Doc, error) {
	if after > d.Count() {
		return Doc{}, errInsertAnchor
	}
	lines := make([]string, 0, len(d.Lines)+len(insertion))
	lines = append(lines, d.Lines[:after]...)
	lines = append(lines, insertion...)
	lines = append(lines, d.Lines[after:]...)
	return Doc{Lines: lines, TrailingNewline: d.TrailingNewline}, nil
}

func TextLines(text []byte) ([]string, error) {
	s := string(text)
	if !utf8Valid(s) {
		return nil, errNotUTF8
	}
	lines := strings.Split(s, "\n")
	if strings.HasSuffix(s, "\n") {
		lines = lines[:len(lines)-1]
	}
	return lines, nil
}

func SpliceLines(prior []byte, from, to uint64, replacement []byte) ([]byte, error) {
	doc, err := ParseDoc(prior)
	if err != nil {
		return nil, err
	}
	lines, err := TextLines(replacement)
	if err != nil {
		return nil, err
	}
	next, err := doc.Splice(from, to, lines)
	if err != nil {
		return nil, err
	}
	return next.Render(), nil
}

func InsertLines(prior []byte, after uint64, insertion []byte) ([]byte, error) {
	doc, err := ParseDoc(prior)
	if err != nil {
		return nil, err
	}
	lines, err := TextLines(insertion)
	if err != nil {
		return nil, err
	}
	next, err := doc.Insert(after, lines)
	if err != nil {
		return nil, err
	}
	return next.Render(), nil
}

func EncodeBlock(lines []string) []byte {
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

func DecodeBlock(bytes []byte) ([]string, error) {
	if len(bytes) == 0 {
		return nil, nil
	}
	text := string(bytes)
	if !utf8Valid(text) {
		return nil, errNotUTF8
	}
	lines := strings.Split(text, "\n")
	tail := lines[len(lines)-1]
	lines = lines[:len(lines)-1]
	if tail != "" {
		return nil, errBlockNewline
	}
	return lines, nil
}

func EncodeAnchor(line string, present bool) []byte {
	if !present {
		return nil
	}
	return append([]byte{1}, line...)
}

func DecodeAnchor(bytes []byte) (string, bool, error) {
	if len(bytes) == 0 {
		return "", false, nil
	}
	if bytes[0] != 1 {
		return "", false, errAnchorMarker
	}
	text := string(bytes[1:])
	if !utf8Valid(text) {
		return "", false, errNotUTF8
	}
	if strings.Contains(text, "\n") {
		return "", false, errAnchorOneLine
	}
	return text, true, nil
}

func locateBlock(doc Doc, post, anchor []byte, hint uint64) (int, error) {
	postLines, err := DecodeBlock(post)
	if err != nil {
		return 0, err
	}
	if len(postLines) > 0 {
		var starts []int
		if len(doc.Lines) >= len(postLines) {
			for start := 0; start <= len(doc.Lines)-len(postLines); start++ {
				if equalLines(doc.Lines[start:start+len(postLines)], postLines) {
					starts = append(starts, start)
				}
			}
		}
		return pickUnique(starts, hint, errGoneReplaced)
	}
	line, present, err := DecodeAnchor(anchor)
	if err != nil {
		return 0, err
	}
	if !present {
		return 0, nil
	}
	var starts []int
	for index, text := range doc.Lines {
		if text == line {
			starts = append(starts, index+1)
		}
	}
	kept := starts[:0]
	for _, start := range starts {
		if start <= len(doc.Lines) {
			kept = append(kept, start)
		}
	}
	return pickUnique(kept, hint, errGoneAnchor)
}

func pickUnique(starts []int, hint uint64, missing error) (int, error) {
	switch len(starts) {
	case 0:
		return 0, missing
	case 1:
		return starts[0], nil
	default:
		if hint >= 1 && containsInt(starts, int(hint-1)) {
			return int(hint - 1), nil
		}
		return 0, errAmbiguous
	}
}

func restoreBlock(doc Doc, pre, post, anchor []byte, hint uint64) (Doc, error) {
	at, err := locateBlock(doc, post, anchor, hint)
	if err != nil {
		return Doc{}, err
	}
	preLines, err := DecodeBlock(pre)
	if err != nil {
		return Doc{}, err
	}
	postLines, err := DecodeBlock(post)
	if err != nil {
		return Doc{}, err
	}
	if len(postLines) == 0 {
		return doc.Insert(uint64(at), preLines)
	}
	return doc.Splice(uint64(at)+1, uint64(at)+uint64(len(postLines)), preLines)
}

func RestoreBytes(prior, pre, post, anchor []byte, hint uint64) ([]byte, error) {
	doc, err := ParseDoc(prior)
	if err != nil {
		return nil, err
	}
	next, err := restoreBlock(doc, pre, post, anchor, hint)
	if err != nil {
		return nil, err
	}
	return next.Render(), nil
}

func equalLines(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func containsInt(values []int, want int) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func utf8Valid(text string) bool {
	return utf8.ValidString(text)
}
