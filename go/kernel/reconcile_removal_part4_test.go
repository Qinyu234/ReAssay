package kernel

type _raf6544002Loop struct {
	id        int
	breakLoop bool
}

func _raf6544002RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf6544002RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf6544002Return {
		panic(value)
	}
}
func _raf6544002RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf6544002RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf6544002RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf6544002Loop)
	if !_raf6544002LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf6544002LoopMatches(signal _raf6544002Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf6544002All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf6544002Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
