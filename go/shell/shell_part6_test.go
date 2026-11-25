package shell

import "strings"

func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bStep14() {
	__ractx.v0.Fatalf("default browser fallback is wrong: %q %v", __ractx.v1.name, __ractx.v1.args)
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bThen13() {
	__ractx._ra85d6cb1bStep14()
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bIf11() {
	if __ractx._ra85d6cb1bCond12() {
		__ractx._ra85d6cb1bThen13()
	}
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bCond16() bool {
	return !strings.Contains(__ractx.v3, "normal tab")
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bStep18() {
	__ractx.v0.Fatalf("how = %q, should indicate a regular tab", __ractx.v3)
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bThen17() {
	__ractx._ra85d6cb1bStep18()
}
func (__ractx *_ra85d6cb1bCtx) _ra85d6cb1bIf15() {
	if __ractx._ra85d6cb1bCond16() {
		__ractx._ra85d6cb1bThen17()
	}
}
func (__ractx *_ra85d6cb1bCtx) execute() {
	__ractx._ra85d6cb1bStep1()
	__ractx._ra85d6cb1bStep2()
	__ractx._ra85d6cb1bStep3()
	__ractx._ra85d6cb1bStep4()
	__ractx._ra85d6cb1bStep5()
	__ractx._ra85d6cb1bStep6()
	__ractx._ra85d6cb1bIf7()
	__ractx._ra85d6cb1bIf11()
	__ractx._ra85d6cb1bIf15()
}

var _ra85d6cb1bReturn = &struct{}{}

type _ra85d6cb1bLoop struct {
	id        int
	breakLoop bool
}

func _ra85d6cb1bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra85d6cb1bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra85d6cb1bReturn {
		panic(value)
	}
}
func _ra85d6cb1bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra85d6cb1bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra85d6cb1bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra85d6cb1bLoop)
	if !_ra85d6cb1bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra85d6cb1bLoopMatches(signal _ra85d6cb1bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra85d6cb1bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra85d6cb1bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
