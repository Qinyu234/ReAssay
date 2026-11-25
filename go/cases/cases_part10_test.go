package cases

import (
	"testing"
)

func (__ractx *_ra61f244c6Ctx) _ra61f244c6If14() {
	if __ractx._ra61f244c6Cond15() {
		__ractx._ra61f244c6Then16()
	}
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Step18() {
	__ractx.v0.Run(__ractx.v4.ID,
		func(t *testing.T) { (&reassayLit27431b23Capture{v0: __ractx, v1: t}).reassayLit27431b23(t) })
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Loop12() {
	__ractx._ra61f244c6Step13()
	__ractx._ra61f244c6If14()
	__ractx._ra61f244c6Step18()
}
func (__ractx *_ra61f244c6Ctx) _ra61f244c6Range10() {
	__ractx._ra61f244c6RangeValue11()
	for _, __ractx.v3 = range __ractx.t7 {
		if _ra61f244c6RunLoop(1, func() {
			__ractx._ra61f244c6Loop12()
		}) {
			return
		}
	}
}
func (__ractx *_ra61f244c6Ctx) execute() {
	__ractx._ra61f244c6If1()
	__ractx._ra61f244c6Step5()
	__ractx._ra61f244c6If6()
	__ractx._ra61f244c6Range10()
}

var _ra61f244c6Return = &struct{}{}

type _ra61f244c6Loop struct {
	id        int
	breakLoop bool
}

func _ra61f244c6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra61f244c6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra61f244c6Return {
		panic(value)
	}
}
func _ra61f244c6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra61f244c6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra61f244c6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra61f244c6Loop)
	if !_ra61f244c6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra61f244c6LoopMatches(signal _ra61f244c6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra61f244c6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
