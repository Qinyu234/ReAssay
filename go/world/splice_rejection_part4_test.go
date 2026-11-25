package world

func _rac3970833RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac3970833RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac3970833RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac3970833Loop)
	if !_rac3970833LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac3970833LoopMatches(signal _rac3970833Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac3970833All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac3970833Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
