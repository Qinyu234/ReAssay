package auth

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func parsePath(path string) ([]string, error) {
	if path == "" {
		return nil, fmt.Errorf("path is empty")
	}
	if !utf8.ValidString(path) {
		return nil, fmt.Errorf("not valid UTF-8")
	}
	if strings.HasPrefix(path, "/") || strings.HasPrefix(path, `\`) {
		return nil, fmt.Errorf("not a world-root-relative path")
	}
	if strings.HasSuffix(path, "/") {
		return nil, fmt.Errorf("has a trailing slash, so the path meaning is ambiguous")
	}
	if strings.ContainsAny(path, `\:`) {
		return nil, fmt.Errorf("contains a backslash or colon (path separator, volume label, or alternate data stream); refusing to guess")
	}
	if strings.IndexFunc(path, unicode.IsControl) >= 0 {
		return nil, fmt.Errorf("contains a control character")
	}
	segments := strings.Split(path, "/")
	for _, segment := range segments {
		switch segment {
		case "":
			return nil, fmt.Errorf("contains an empty path segment")
		case ".":
			return nil, fmt.Errorf("contains a . path segment")
		case "..":
			return nil, fmt.Errorf("contains a .. path segment")
		}
	}
	return segments, nil
}
