package kernel

type _ra36e7f7c0Loop struct {
	id        int
	breakLoop bool
}

func _ra36e7f7c0RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra36e7f7c0RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra36e7f7c0Return {
		panic(value)
	}
}
func _ra36e7f7c0RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra36e7f7c0RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra36e7f7c0RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra36e7f7c0Loop)
	if !_ra36e7f7c0LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra36e7f7c0LoopMatches(signal _ra36e7f7c0Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra36e7f7c0All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra36e7f7c0Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
