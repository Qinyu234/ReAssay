package world

import "strings"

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
