package cases

import (
	"fmt"
	"go/parser"
	"go/token"
	"path/filepath"
	"strconv"
	"strings"
)

func hasSourceComment(path string, raw []byte) (bool, error) {
	if filepath.Ext(path) == ".go" {
		file, err := parser.ParseFile(token.NewFileSet(), path, raw, parser.ParseComments)
		if err != nil {
			return false, fmt.Errorf("%s: parse Go source: %w", path, err)
		}
		return len(file.Comments) != 0, nil
	}
	text := string(raw)
	if filepath.Ext(path) == ".py" {
		return strings.Contains(text, "#"), nil
	}
	return strings.Contains(text, "//") || strings.Contains(text, "/*"), nil
}

func hasHan(text string) bool {
	for _, r := range text {
		if isHanRune(r) {
			return true
		}
	}
	return hasHanEscape(text)
}

func isHanRune(r rune) bool {
	switch {
	case r >= '\u3400' && r <= '\u4dbf':
		return true
	case r >= '\u4e00' && r <= '\u9fff':
		return true
	case r >= '\uf900' && r <= '\ufaff':
		return true
	case r >= '\U00020000' && r <= '\U000323af':
		return true
	}
	return false
}

func hasHanEscape(text string) bool {
	for index := 0; index+6 <= len(text); index++ {
		if text[index] != '\\' || text[index+1] != 'u' {
			continue
		}
		value, err := strconv.ParseUint(text[index+2:index+6], 16, 16)
		if err == nil && isHanRune(rune(value)) {
			return true
		}
	}
	return false
}
