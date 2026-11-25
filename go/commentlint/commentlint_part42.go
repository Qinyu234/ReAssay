package commentlint

import (
	"strings"
	"unicode/utf8"
)

func _raa4954ac7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa4954ac7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa4954ac7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa4954ac7Loop)
	if !_raa4954ac7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa4954ac7LoopMatches(signal _raa4954ac7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa4954ac7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa4954ac7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func normalizeNewlines(text string) string {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	return strings.ReplaceAll(text, "\r", "\n")
}
func cleanText(text string) string {
	text = normalizeNewlines(text)
	text = strings.ReplaceAll(text, "\n", " ")
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > 160 {
		text = string([]rune(text)[:160])
	}
	return text
}
