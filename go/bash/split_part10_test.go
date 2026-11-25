package bash

import "reflect"

func (__ractx *_ra206b858aCtx) _ra206b858aCond11() bool {
	return !reflect.DeepEqual(withoutPos(__ractx.v4), __ractx.v3)
}
func (__ractx *_ra206b858aCtx) _ra206b858aStep13() {
	__ractx.v0.Errorf("Split(%q) = %v, want %v", __ractx.v2, __ractx.v4, __ractx.v3)
}
func (__ractx *_ra206b858aCtx) _ra206b858aThen12() {
	__ractx._ra206b858aStep13()
}
func (__ractx *_ra206b858aCtx) _ra206b858aIf10() {
	if __ractx._ra206b858aCond11() {
		__ractx._ra206b858aThen12()
	}
}
func (__ractx *_ra206b858aCtx) _ra206b858aLoop4() {
	__ractx._ra206b858aStep5()
	__ractx._ra206b858aIf6()
	__ractx._ra206b858aIf10()
}
func (__ractx *_ra206b858aCtx) _ra206b858aRange2() {
	__ractx._ra206b858aRangeValue3()
	for __ractx.v2, __ractx.v3 = range __ractx.t7 {
		if _ra206b858aRunLoop(1, func() {
			__ractx._ra206b858aLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra206b858aCtx) execute() {
	__ractx._ra206b858aStep1()
	__ractx._ra206b858aRange2()
}

var _ra206b858aReturn = &struct{}{}

type _ra206b858aLoop struct {
	id        int
	breakLoop bool
}

func _ra206b858aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra206b858aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra206b858aReturn {
		panic(value)
	}
}
func _ra206b858aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra206b858aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra206b858aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra206b858aLoop)
	if !_ra206b858aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra206b858aLoopMatches(signal _ra206b858aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra206b858aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra206b858aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
