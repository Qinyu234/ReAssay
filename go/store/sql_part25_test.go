package store

import "strings"

func (__ractx *_ra9f106fecCtx) _ra9f106fecCond24() bool {
	return __ractx.v11 == nil || !strings.Contains(__ractx.v11.Error(), __ractx.v9.says)
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecStep26() {
	__ractx.v0.Errorf("databasePath(%q) = %q, %v, want %q", __ractx.v9.url, __ractx.v10, __ractx.v11, __ractx.v9.says)
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecThen25() {
	__ractx._ra9f106fecStep26()
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecIf23() {
	if __ractx._ra9f106fecCond24() {
		__ractx._ra9f106fecThen25()
	}
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecLoop21() {
	__ractx._ra9f106fecStep22()
	__ractx._ra9f106fecIf23()
}
func (__ractx *_ra9f106fecCtx) _ra9f106fecRange19() {
	__ractx._ra9f106fecRangeValue20()
	for _, __ractx.v9 = range __ractx.t14 {
		if _ra9f106fecRunLoop(2, func() {
			__ractx._ra9f106fecLoop21()
		}) {
			return
		}
	}
}
func (__ractx *_ra9f106fecCtx) execute() {
	__ractx._ra9f106fecStep1()
	__ractx._ra9f106fecStep2()
	__ractx._ra9f106fecStep3()
	__ractx._ra9f106fecStep4()
	__ractx._ra9f106fecStep5()
	__ractx._ra9f106fecRange6()
	__ractx._ra9f106fecStep18()
	__ractx._ra9f106fecRange19()
}

var _ra9f106fecReturn = &struct{}{}

type _ra9f106fecLoop struct {
	id        int
	breakLoop bool
}

func _ra9f106fecRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9f106fecRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9f106fecReturn {
		panic(value)
	}
}
func _ra9f106fecRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9f106fecRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9f106fecRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9f106fecLoop)
	if !_ra9f106fecLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9f106fecLoopMatches(signal _ra9f106fecLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9f106fecAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9f106fecAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
