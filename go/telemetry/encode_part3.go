package telemetry

func _ra8ca89f76LoopMatches(signal _ra8ca89f76Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8ca89f76All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8ca89f76Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
