package auth

func (__ractx *_raa435496eCtx) _raa435496eThen19() {
	{
		__ractx.t1, __ractx.t2 = nil, false
		panic(_raa435496eReturn)
	}
}
func (__ractx *_raa435496eCtx) _raa435496eIf17() {
	if __ractx._raa435496eCond18() {
		__ractx._raa435496eThen19()
	}
}
func (__ractx *_raa435496eCtx) _raa435496eLoop16() {
	__ractx._raa435496eIf17()
}
func (__ractx *_raa435496eCtx) _raa435496eRange14() {
	__ractx._raa435496eRangeValue15()
	for _, __ractx.v4 = range __ractx.t6 {
		if _raa435496eRunLoop(1, func() {
			__ractx._raa435496eLoop16()
		}) {
			return
		}
	}
}
func (__ractx *_raa435496eCtx) execute() {
	__ractx._raa435496eIf1()
	__ractx._raa435496eIf4()
	__ractx._raa435496eIf7()
	__ractx._raa435496eIf10()
	__ractx._raa435496eStep13()
	__ractx._raa435496eRange14()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, true
		panic(_raa435496eReturn)
	}
}

var _raa435496eReturn = &struct{}{}

type _raa435496eLoop struct {
	id        int
	breakLoop bool
}

func _raa435496eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa435496eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa435496eReturn {
		panic(value)
	}
}
func _raa435496eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa435496eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa435496eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa435496eLoop)
	if !_raa435496eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa435496eLoopMatches(signal _raa435496eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa435496eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa435496eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
