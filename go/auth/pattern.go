package auth

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"
)

func parsePattern(pattern string) ([]string, bool) {
	if pattern == "" || !utf8.ValidString(pattern) {
		return nil, false
	}
	if strings.HasPrefix(pattern, "/") || strings.HasSuffix(pattern, "/") {
		return nil, false
	}
	if strings.ContainsAny(pattern, `\:`) {
		return nil, false
	}
	if strings.IndexFunc(pattern, unicode.IsControl) >= 0 {
		return nil, false
	}
	segments := strings.Split(pattern, "/")
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return nil, false
		}
	}
	return segments, true
}
