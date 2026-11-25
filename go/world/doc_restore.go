package world

import "unicode/utf8"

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
