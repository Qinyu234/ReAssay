package telemetry

type _ra802d9361Loop struct {
	id        int
	breakLoop bool
}

func _ra802d9361RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra802d9361RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra802d9361Return {
		panic(value)
	}
}
func _ra802d9361RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra802d9361RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra802d9361RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra802d9361Loop)
	if !_ra802d9361LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra802d9361LoopMatches(signal _ra802d9361Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra802d9361All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra802d9361Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
