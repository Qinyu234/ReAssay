package reversibility

func _ra5736bcc6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5736bcc6Loop)
	if !_ra5736bcc6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5736bcc6LoopMatches(signal _ra5736bcc6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5736bcc6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5736bcc6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
