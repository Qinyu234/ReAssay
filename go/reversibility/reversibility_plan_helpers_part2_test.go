package reversibility

var _rac0b1b6c4Return = &struct{}{}

type _rac0b1b6c4Loop struct {
	id        int
	breakLoop bool
}

func _rac0b1b6c4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac0b1b6c4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac0b1b6c4Return {
		panic(value)
	}
}
func _rac0b1b6c4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac0b1b6c4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac0b1b6c4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac0b1b6c4Loop)
	if !_rac0b1b6c4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac0b1b6c4LoopMatches(signal _rac0b1b6c4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac0b1b6c4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac0b1b6c4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
