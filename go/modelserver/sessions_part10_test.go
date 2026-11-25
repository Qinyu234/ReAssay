package modelserver_test

type _rad35392d8Loop struct {
	id        int
	breakLoop bool
}

func _rad35392d8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad35392d8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad35392d8Return {
		panic(value)
	}
}
func _rad35392d8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad35392d8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad35392d8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad35392d8Loop)
	if !_rad35392d8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad35392d8LoopMatches(signal _rad35392d8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad35392d8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad35392d8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
