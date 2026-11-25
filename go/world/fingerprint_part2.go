package world

var _ra80fb2409Return = &struct{}{}

type _ra80fb2409Loop struct {
	id        int
	breakLoop bool
}

func _ra80fb2409RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra80fb2409RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra80fb2409Return {
		panic(value)
	}
}
func _ra80fb2409RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra80fb2409RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra80fb2409RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra80fb2409Loop)
	if !_ra80fb2409LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra80fb2409LoopMatches(signal _ra80fb2409Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra80fb2409All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra80fb2409Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
