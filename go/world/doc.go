package world

// 行模型：显式携带「末行有无换行」。行号一律 1 起算（与 sed 2d / 1,3p 一致）。
//
// 照 v1 的 Doc（.scratch/kernel-v1/src/instruction.rs:593）。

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

// Doc 是一份按行切开的文本。
type Doc struct {
	Lines           []string
	TrailingNewline bool
}

// ParseDoc 解析前像。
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

// Render 还原成字节。没有行就是空文件。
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

// Count 是行数。
func (d Doc) Count() uint64 { return uint64(len(d.Lines)) }

// Range 取原行区间文本（行间 \n，不带末尾换行）——逆元只存这一段。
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

// Splice 用 replacement 行替换 from..=to 行。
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

// Insert 在第 after 行之后插入（after == 0 即插到最前）。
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

// TextLines 把一段字节当作文本行（"" ＝ 一个空行）。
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

// SpliceLines 是「按行替换」的一步到位版本。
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

// InsertLines 是「按行插入」的一步到位版本。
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

// EncodeBlock 行块编码：每行后跟一个 \n；空字节＝零行。
// 这样「一个空行」＝"\n"，与「没有行」分得开。
func EncodeBlock(lines []string) []byte {
	var b strings.Builder
	for _, line := range lines {
		b.WriteString(line)
		b.WriteByte('\n')
	}
	return []byte(b.String())
}

// DecodeBlock 是 EncodeBlock 的逆。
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

// EncodeAnchor 只对纯插入有意义：一行内容，None＝文件最前。
// 前缀 \x01 表示「有锚」——否则「前一行是空行」会被当成「插到文件最前」。
func EncodeAnchor(line string, present bool) []byte {
	if !present {
		return nil
	}
	return append([]byte{1}, line...)
}

// DecodeAnchor 是 EncodeAnchor 的逆。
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

// locateBlock 判断这块现在在哪（0 起的行索引）。找到唯一一处才用；多处相同块
// 交给 hint 挑，hint 也对不上就拒——不猜。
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

// restoreBlock 把 post 那几行换成 pre（post 为空＝在锚点后插入 pre）。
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

// RestoreBytes 是在字节层面应用一次内容锚定还原；重放也用这一份，
// 免得两处语义分家。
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

// utf8Valid 判断字节串是不是合法 UTF-8。
func utf8Valid(text string) bool {
	return utf8.ValidString(text)
}
