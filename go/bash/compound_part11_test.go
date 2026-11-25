package bash

var _ra7153d070Return = &struct{}{}

type _ra7153d070Loop struct {
	id        int
	breakLoop bool
}

func _ra7153d070RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7153d070RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7153d070Return {
		panic(value)
	}
}
func _ra7153d070RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7153d070RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7153d070RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7153d070Loop)
	if !_ra7153d070LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7153d070LoopMatches(signal _ra7153d070Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7153d070All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7153d070Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
