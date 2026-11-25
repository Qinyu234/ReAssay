package bash

func (__ractx *_rac98188eaCtx) _rac98188eaRange6() {
	__ractx._rac98188eaRangeValue7()
	for _, __ractx.v4 = range __ractx.t11 {
		if _rac98188eaRunLoop(2, func() {
			__ractx._rac98188eaLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_rac98188eaCtx) _rac98188eaLoop5() {
	__ractx._rac98188eaRange6()
}
func (__ractx *_rac98188eaCtx) _rac98188eaRange3() {
	__ractx._rac98188eaRangeValue4()
	for _, __ractx.v3 = range __ractx.t10 {
		if _rac98188eaRunLoop(1, func() {
			__ractx._rac98188eaLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_rac98188eaCtx) _rac98188eaCond15() bool {
	return _raAny(func() bool {
		return __ractx.v8 != nil
	}, func() bool {
		return len(__ractx.v7) != 1
	}, func() bool {
		return __ractx.v7[0] != "a.txt"
	})
}
func (__ractx *_rac98188eaCtx) _rac98188eaIfInit16() {
	__ractx.v7, __ractx.v8 = __ractx.v1.List()
}
func (__ractx *_rac98188eaCtx) _rac98188eaStep18() {
	__ractx.v0.Fatalf("world changed: %v, %v", __ractx.v7, __ractx.v8)
}
func (__ractx *_rac98188eaCtx) _rac98188eaThen17() {
	__ractx._rac98188eaStep18()
}
func (__ractx *_rac98188eaCtx) _rac98188eaIf14() {
	__ractx._rac98188eaIfInit16()
	if __ractx._rac98188eaCond15() {
		__ractx._rac98188eaThen17()
	}
}
func (__ractx *_rac98188eaCtx) execute() {
	__ractx._rac98188eaStep1()
	__ractx._rac98188eaStep2()
	__ractx._rac98188eaRange3()
	__ractx._rac98188eaIf14()
}

var _rac98188eaReturn = &struct{}{}

type _rac98188eaLoop struct {
	id        int
	breakLoop bool
}

func _rac98188eaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac98188eaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac98188eaReturn {
		panic(value)
	}
}
func _rac98188eaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac98188eaRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac98188eaRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac98188eaLoop)
	if !_rac98188eaLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac98188eaLoopMatches(signal _rac98188eaLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
