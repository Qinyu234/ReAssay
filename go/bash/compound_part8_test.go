package bash

import "strings"

func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07Cond11() bool {
	return !strings.Contains(__ractx.v4.Error(), __ractx.v3)
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07Step13() {
	__ractx.v0.Errorf("%q error = %v, want %q", __ractx.v2, __ractx.v4, __ractx.v3)
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07Then12() {
	__ractx._ra6cd0ed07Step13()
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07If10() {
	if __ractx._ra6cd0ed07Cond11() {
		__ractx._ra6cd0ed07Then12()
	}
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07Loop4() {
	__ractx._ra6cd0ed07Step5()
	__ractx._ra6cd0ed07If6()
	__ractx._ra6cd0ed07If10()
}
func (__ractx *_ra6cd0ed07Ctx) _ra6cd0ed07Range2() {
	__ractx._ra6cd0ed07RangeValue3()
	for __ractx.v2, __ractx.v3 = range __ractx.t6 {
		if _ra6cd0ed07RunLoop(1, func() {
			__ractx._ra6cd0ed07Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra6cd0ed07Ctx) execute() {
	__ractx._ra6cd0ed07Step1()
	__ractx._ra6cd0ed07Range2()
}

var _ra6cd0ed07Return = &struct{}{}

type _ra6cd0ed07Loop struct {
	id        int
	breakLoop bool
}

func _ra6cd0ed07RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6cd0ed07RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6cd0ed07Return {
		panic(value)
	}
}
func _ra6cd0ed07RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6cd0ed07RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6cd0ed07RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6cd0ed07Loop)
	if !_ra6cd0ed07LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6cd0ed07LoopMatches(signal _ra6cd0ed07Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6cd0ed07All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra6cd0ed07Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
