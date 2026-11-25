package world

var _ra3259e0c6Return = &struct{}{}

type _ra3259e0c6Loop struct {
	id        int
	breakLoop bool
}

func _ra3259e0c6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3259e0c6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3259e0c6Return {
		panic(value)
	}
}
func _ra3259e0c6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3259e0c6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3259e0c6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3259e0c6Loop)
	if !_ra3259e0c6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3259e0c6LoopMatches(signal _ra3259e0c6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3259e0c6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3259e0c6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
