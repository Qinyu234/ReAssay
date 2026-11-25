package world

import "strings"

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
