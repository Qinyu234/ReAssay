package bash

import "strings"

func _ra5b25dafRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5b25dafRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5b25dafRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5b25dafLoop)
	if !_ra5b25dafLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5b25dafLoopMatches(signal _ra5b25dafLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5b25dafAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5b25dafAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func numericPrefix(line string) string {
	fields := strings.Fields(line)
	if len(fields) == 0 {
		return line
	}
	return fields[0]
}
func splitTextLines(text string) []string {
	if text == "" {
		return nil
	}
	lines := strings.Split(text, "\n")
	if strings.HasSuffix(text, "\n") {
		lines = lines[:len(lines)-1]
	}
	return lines
}
func joinLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}
