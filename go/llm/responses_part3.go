package llm

type _ra7095542aLoop struct {
	id        int
	breakLoop bool
}

func _ra7095542aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7095542aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7095542aReturn {
		panic(value)
	}
}
func _ra7095542aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7095542aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7095542aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7095542aLoop)
	if !_ra7095542aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7095542aLoopMatches(signal _ra7095542aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7095542aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7095542aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
