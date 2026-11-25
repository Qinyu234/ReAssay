package world

func _rac9d9e6e4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac9d9e6e4Loop)
	if !_rac9d9e6e4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac9d9e6e4LoopMatches(signal _rac9d9e6e4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac9d9e6e4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac9d9e6e4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
