package agent

var _ra54867927Return = &struct{}{}

type _ra54867927Loop struct {
	id        int
	breakLoop bool
}

func _ra54867927RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra54867927RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra54867927Return {
		panic(value)
	}
}
func _ra54867927RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra54867927RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra54867927RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra54867927Loop)
	if !_ra54867927LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra54867927LoopMatches(signal _ra54867927Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra54867927All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra54867927Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
