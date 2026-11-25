package hlc

type _rafb3e4b20Loop struct {
	id        int
	breakLoop bool
}

func _rafb3e4b20RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafb3e4b20RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafb3e4b20Return {
		panic(value)
	}
}
func _rafb3e4b20RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafb3e4b20RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafb3e4b20RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafb3e4b20Loop)
	if !_rafb3e4b20LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafb3e4b20LoopMatches(signal _rafb3e4b20Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafb3e4b20All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafb3e4b20Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
