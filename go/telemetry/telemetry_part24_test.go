package telemetry

func (__ractx *_raf8e3b6f6Ctx) _raf8e3b6f6If51() {
	__ractx._raf8e3b6f6IfInit53()
	if __ractx._raf8e3b6f6Cond52() {
		__ractx._raf8e3b6f6Then54()
	}
}
func (__ractx *_raf8e3b6f6Ctx) execute() {
	__ractx._raf8e3b6f6Step1()
	__ractx._raf8e3b6f6If2()
	__ractx._raf8e3b6f6Step6()
	__ractx._raf8e3b6f6Step7()
	__ractx._raf8e3b6f6Step8()
	__ractx._raf8e3b6f6Step9()
	__ractx._raf8e3b6f6Step10()
	__ractx._raf8e3b6f6If11()
	__ractx._raf8e3b6f6Step16()
	__ractx._raf8e3b6f6If17()
	__ractx._raf8e3b6f6Step21()
	__ractx._raf8e3b6f6If22()
	__ractx._raf8e3b6f6If27()
	__ractx._raf8e3b6f6If32()
	__ractx._raf8e3b6f6If37()
	__ractx._raf8e3b6f6If41()
	__ractx._raf8e3b6f6If46()
	__ractx._raf8e3b6f6If51()
}

var _raf8e3b6f6Return = &struct{}{}

type _raf8e3b6f6Loop struct {
	id        int
	breakLoop bool
}

func _raf8e3b6f6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf8e3b6f6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf8e3b6f6Return {
		panic(value)
	}
}
func _raf8e3b6f6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf8e3b6f6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf8e3b6f6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf8e3b6f6Loop)
	if !_raf8e3b6f6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf8e3b6f6LoopMatches(signal _raf8e3b6f6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf8e3b6f6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf8e3b6f6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
