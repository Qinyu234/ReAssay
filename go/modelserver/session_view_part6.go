package modelserver

func (__ractx *_ra90a0c32aCtx) _ra90a0c32aIf12() {
	if __ractx._ra90a0c32aCond13() {
		__ractx._ra90a0c32aThen14()
	}
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aThen11() {
	__ractx._ra90a0c32aIf12()
	{
		__ractx.t4 = nil
		panic(_ra90a0c32aReturn)
	}
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aIf9() {
	if __ractx._ra90a0c32aCond10() {
		__ractx._ra90a0c32aThen11()
	}
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aLoop8() {
	__ractx._ra90a0c32aIf9()
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aRange6() {
	__ractx._ra90a0c32aRangeValue7()
	for _, __ractx.v8 = range __ractx.t10 {
		if _ra90a0c32aRunLoop(1, func() {
			__ractx._ra90a0c32aLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra90a0c32aCtx) execute() {
	__ractx._ra90a0c32aStep1()
	__ractx._ra90a0c32aIf2()
	__ractx._ra90a0c32aStep5()
	__ractx._ra90a0c32aRange6()
	{
		__ractx.t4 = __ractx.v0.Append(__ractx.v5, __ractx.v7)
		panic(_ra90a0c32aReturn)
	}
}

var _ra90a0c32aReturn = &struct{}{}

type _ra90a0c32aLoop struct {
	id        int
	breakLoop bool
}

func _ra90a0c32aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra90a0c32aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra90a0c32aReturn {
		panic(value)
	}
}
func _ra90a0c32aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra90a0c32aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra90a0c32aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra90a0c32aLoop)
	if !_ra90a0c32aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra90a0c32aLoopMatches(signal _ra90a0c32aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra90a0c32aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra90a0c32aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
