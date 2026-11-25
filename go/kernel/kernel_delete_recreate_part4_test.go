package kernel

type _rab7ed82f2Loop struct {
	id        int
	breakLoop bool
}

func _rab7ed82f2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab7ed82f2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab7ed82f2Return {
		panic(value)
	}
}
func _rab7ed82f2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab7ed82f2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab7ed82f2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab7ed82f2Loop)
	if !_rab7ed82f2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab7ed82f2LoopMatches(signal _rab7ed82f2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab7ed82f2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab7ed82f2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
