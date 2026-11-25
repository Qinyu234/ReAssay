package bash

func _ra14adc20aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra14adc20aLoop)
	if !_ra14adc20aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra14adc20aLoopMatches(signal _ra14adc20aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra14adc20aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra14adc20aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
