package world

import "path/filepath"

func (__ractx *_ra367ede8fCtx) _ra367ede8fIf2() {
	__ractx._ra367ede8fIfInit4()
	if __ractx._ra367ede8fCond3() {
		__ractx._ra367ede8fThen5()
	}
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fStep7() {
	__ractx.v3, __ractx.v4 = __ractx.v1.List()
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fStep11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fThen10() {
	__ractx._ra367ede8fStep11()
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fIf8() {
	if __ractx._ra367ede8fCond9() {
		__ractx._ra367ede8fThen10()
	}
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fRangeValue13() {
	__ractx.t7 = __ractx.v3
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fCond16() bool {
	return filepath.ToSlash(__ractx.v5) == StateDir ||
		len(__ractx.v5) >= len(StateDir) && __ractx.v5[:len(StateDir)] == StateDir
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fStep18() {
	__ractx.v0.Fatalf("state dir leaked into the world: %v", __ractx.v3)
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fThen17() {
	__ractx._ra367ede8fStep18()
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fIf15() {
	if __ractx._ra367ede8fCond16() {
		__ractx._ra367ede8fThen17()
	}
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fLoop14() {
	__ractx._ra367ede8fIf15()
}
func (__ractx *_ra367ede8fCtx) _ra367ede8fRange12() {
	__ractx._ra367ede8fRangeValue13()
	for _, __ractx.v5 = range __ractx.t7 {
		if _ra367ede8fRunLoop(1, func() {
			__ractx._ra367ede8fLoop14()
		}) {
			return
		}
	}
}
func (__ractx *_ra367ede8fCtx) execute() {
	__ractx._ra367ede8fStep1()
	__ractx._ra367ede8fIf2()
	__ractx._ra367ede8fStep7()
	__ractx._ra367ede8fIf8()
	__ractx._ra367ede8fRange12()
}

var _ra367ede8fReturn = &struct{}{}

type _ra367ede8fLoop struct {
	id        int
	breakLoop bool
}

func _ra367ede8fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra367ede8fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra367ede8fReturn {
		panic(value)
	}
}
func _ra367ede8fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra367ede8fRecoverLoop(id, recover())
	}()
	fn()
	return
}
