package world

type _ra127a4e19Loop struct {
	id        int
	breakLoop bool
}

func _ra127a4e19RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra127a4e19RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra127a4e19Return {
		panic(value)
	}
}
func _ra127a4e19RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra127a4e19RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra127a4e19RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra127a4e19Loop)
	if !_ra127a4e19LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra127a4e19LoopMatches(signal _ra127a4e19Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra127a4e19All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra127a4e19Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
