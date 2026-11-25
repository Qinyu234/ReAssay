package main

func _ra5139acb6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5139acb6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5139acb6Return {
		panic(value)
	}
}
func _ra5139acb6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra5139acb6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra5139acb6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5139acb6Loop)
	if !_ra5139acb6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5139acb6LoopMatches(signal _ra5139acb6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5139acb6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5139acb6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
