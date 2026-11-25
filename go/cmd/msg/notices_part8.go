package main

type _rafa78b9f3Loop struct {
	id        int
	breakLoop bool
}

func _rafa78b9f3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafa78b9f3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafa78b9f3Return {
		panic(value)
	}
}
func _rafa78b9f3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafa78b9f3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafa78b9f3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafa78b9f3Loop)
	if !_rafa78b9f3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafa78b9f3LoopMatches(signal _rafa78b9f3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rafa78b9f3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rafa78b9f3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
