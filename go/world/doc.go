package world

import "strings"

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
