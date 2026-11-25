package main

func _ra542f49f1RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra542f49f1RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra542f49f1RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra542f49f1Loop)
	if !_ra542f49f1LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra542f49f1LoopMatches(signal _ra542f49f1Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra542f49f1All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra542f49f1Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
