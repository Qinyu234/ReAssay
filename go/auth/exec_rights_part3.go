package auth

var _raf06aae28Return = &struct{}{}

type _raf06aae28Loop struct {
	id        int
	breakLoop bool
}

func _raf06aae28RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf06aae28RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf06aae28Return {
		panic(value)
	}
}
func _raf06aae28RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf06aae28RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf06aae28RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf06aae28Loop)
	if !_raf06aae28LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf06aae28LoopMatches(signal _raf06aae28Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf06aae28All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf06aae28Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
