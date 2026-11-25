package cases

func (__ractx *_raf9c58fdbCtx) execute() {
	__ractx._raf9c58fdbStep1()
	__ractx._raf9c58fdbStep2()
	__ractx._raf9c58fdbStep3()
	__ractx._raf9c58fdbRange4()
	__ractx._raf9c58fdbIf10()
	__ractx._raf9c58fdbIf16()
	{
		__ractx.t2 = nil
		panic(_raf9c58fdbReturn)
	}
}

var _raf9c58fdbReturn = &struct{}{}

type _raf9c58fdbLoop struct {
	id        int
	breakLoop bool
}

func _raf9c58fdbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf9c58fdbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf9c58fdbReturn {
		panic(value)
	}
}
func _raf9c58fdbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf9c58fdbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf9c58fdbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf9c58fdbLoop)
	if !_raf9c58fdbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf9c58fdbLoopMatches(signal _raf9c58fdbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf9c58fdbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf9c58fdbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
