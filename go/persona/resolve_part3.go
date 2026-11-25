package persona

type _ra8e45952bLoop struct {
	id        int
	breakLoop bool
}

func _ra8e45952bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8e45952bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8e45952bReturn {
		panic(value)
	}
}
func _ra8e45952bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8e45952bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8e45952bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8e45952bLoop)
	if !_ra8e45952bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8e45952bLoopMatches(signal _ra8e45952bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8e45952bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8e45952bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
