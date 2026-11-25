package store

import "testing"

func _ra1bf34f97RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1bf34f97RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1bf34f97Return {
		panic(value)
	}
}
func _ra1bf34f97RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1bf34f97RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1bf34f97RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1bf34f97Loop)
	if !_ra1bf34f97LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1bf34f97LoopMatches(signal _ra1bf34f97Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1bf34f97All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1bf34f97Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestSearchFindsDecodedContent(t *testing.T) {
	st := openTest(t)
	defer closeStore(t, st)
	session := createSession(t, st)
	mustAppend(t, session, Event{Role: "user", Content: "CAFÉ < tag \\ path\nnext 🙂"})
	for _, query := range []string{"café", "< tag", `\ path`, "next", "🙂"} {
		assertSearchSet(t, searchSessions(t, st, query, 10), []string{session.ID()})
	}
}
