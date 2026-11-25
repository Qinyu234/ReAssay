package modelserver_test

func _raafe7ace6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raafe7ace6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raafe7ace6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raafe7ace6Loop)
	if !_raafe7ace6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raafe7ace6LoopMatches(signal _raafe7ace6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raafe7ace6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raafe7ace6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
