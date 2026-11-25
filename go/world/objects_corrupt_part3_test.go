package world

func _ra2dad0adcRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2dad0adcLoop)
	if !_ra2dad0adcLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2dad0adcLoopMatches(signal _ra2dad0adcLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2dad0adcAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2dad0adcAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
