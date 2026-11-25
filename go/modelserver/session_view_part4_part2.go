package modelserver

func _ra36ac8b35RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra36ac8b35RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra36ac8b35RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra36ac8b35Loop)
	if !_ra36ac8b35LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra36ac8b35LoopMatches(signal _ra36ac8b35Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
