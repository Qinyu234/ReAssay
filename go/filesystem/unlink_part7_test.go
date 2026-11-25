package filesystem

func (__ractx *_racbcee973Ctx) _racbcee973If15() {
	__ractx._racbcee973IfInit17()
	if __ractx._racbcee973Cond16() {
		__ractx._racbcee973Then18()
	}
}
func (__ractx *_racbcee973Ctx) execute() {
	__ractx._racbcee973Step1()
	__ractx._racbcee973If2()
	__ractx._racbcee973If6()
	__ractx._racbcee973If11()
	__ractx._racbcee973If15()
}

var _racbcee973Return = &struct{}{}

type _racbcee973Loop struct {
	id        int
	breakLoop bool
}

func _racbcee973RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racbcee973RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racbcee973Return {
		panic(value)
	}
}
func _racbcee973RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racbcee973RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racbcee973RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racbcee973Loop)
	if !_racbcee973LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racbcee973LoopMatches(signal _racbcee973Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racbcee973All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racbcee973Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
