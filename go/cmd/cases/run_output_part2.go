package main

func _ra55a0a9dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra55a0a9dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra55a0a9dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra55a0a9dLoop)
	if !_ra55a0a9dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra55a0a9dLoopMatches(signal _ra55a0a9dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra55a0a9dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra55a0a9dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func boolCount(value bool) int {
	if value {
		return 1
	}
	return 0
}
