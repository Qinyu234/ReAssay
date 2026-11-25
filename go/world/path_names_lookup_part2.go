package world

func _ra58409139RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra58409139RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra58409139RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra58409139Loop)
	if !_ra58409139LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra58409139LoopMatches(signal _ra58409139Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra58409139All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra58409139Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (w *World) invalidateNames() {
	w.nameMu.Lock()
	clear(w.names)
	w.nameMu.Unlock()
}
