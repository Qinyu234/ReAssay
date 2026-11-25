package agent

type _ra48d1a8c8Loop struct {
	id        int
	breakLoop bool
}

func _ra48d1a8c8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra48d1a8c8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra48d1a8c8Return {
		panic(value)
	}
}
func _ra48d1a8c8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra48d1a8c8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra48d1a8c8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra48d1a8c8Loop)
	if !_ra48d1a8c8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra48d1a8c8LoopMatches(signal _ra48d1a8c8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra48d1a8c8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra48d1a8c8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
