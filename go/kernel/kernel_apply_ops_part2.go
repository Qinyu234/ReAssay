package kernel

func (__ractx *_raf24968fbCtx) execute() {
	__ractx._raf24968fbStep1()
	__ractx._raf24968fbRange2()
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, nil
		panic(_raf24968fbReturn)
	}
}

var _raf24968fbReturn = &struct{}{}

type _raf24968fbLoop struct {
	id        int
	breakLoop bool
}

func _raf24968fbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf24968fbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf24968fbReturn {
		panic(value)
	}
}
func _raf24968fbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf24968fbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf24968fbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf24968fbLoop)
	if !_raf24968fbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf24968fbLoopMatches(signal _raf24968fbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf24968fbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf24968fbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
