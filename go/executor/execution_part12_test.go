package executor

import "strings"

func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bIf6() {
	if __ractx._ra8d3aa02bCond7() {
		__ractx._ra8d3aa02bThen8()
	}
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bCond11() bool {
	return !strings.Contains(__ractx.v2, "permission denied")
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bIfInit12() {
	__ractx.v2 = FormatResult(__ractx.v1)
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bStep14() {
	__ractx.v0.Fatalf("model text = %q", __ractx.v2)
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bThen13() {
	__ractx._ra8d3aa02bStep14()
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bIf10() {
	__ractx._ra8d3aa02bIfInit12()
	if __ractx._ra8d3aa02bCond11() {
		__ractx._ra8d3aa02bThen13()
	}
}
func (__ractx *_ra8d3aa02bCtx) execute() {
	__ractx._ra8d3aa02bStep1()
	__ractx._ra8d3aa02bIf2()
	__ractx._ra8d3aa02bIf6()
	__ractx._ra8d3aa02bIf10()
}

var _ra8d3aa02bReturn = &struct{}{}

type _ra8d3aa02bLoop struct {
	id        int
	breakLoop bool
}

func _ra8d3aa02bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8d3aa02bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8d3aa02bReturn {
		panic(value)
	}
}
func _ra8d3aa02bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8d3aa02bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8d3aa02bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8d3aa02bLoop)
	if !_ra8d3aa02bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8d3aa02bLoopMatches(signal _ra8d3aa02bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8d3aa02bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8d3aa02bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
