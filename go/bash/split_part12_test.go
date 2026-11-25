package bash

import "reflect"

func (__ractx *_ra82f30f9aCtx) _ra82f30f9aIf14() {
	__ractx._ra82f30f9aIfInit16()
	if __ractx._ra82f30f9aCond15() {
		__ractx._ra82f30f9aThen17()
	}
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aCond20() bool {
	return !reflect.DeepEqual(__ractx.v7, __ractx.v8)
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aIfInit21() {
	__ractx.v7, __ractx.v8 = wordList(__ractx.v0, "echo 100$"), []string{"echo", "100$"}
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aStep23() {
	__ractx.v0.Fatalf("got %q want %q", __ractx.v7, __ractx.v8)
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aThen22() {
	__ractx._ra82f30f9aStep23()
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aIf19() {
	__ractx._ra82f30f9aIfInit21()
	if __ractx._ra82f30f9aCond20() {
		__ractx._ra82f30f9aThen22()
	}
}
func (__ractx *_ra82f30f9aCtx) execute() {
	__ractx._ra82f30f9aRange1()
	__ractx._ra82f30f9aIf9()
	__ractx._ra82f30f9aIf14()
	__ractx._ra82f30f9aIf19()
}

var _ra82f30f9aReturn = &struct{}{}

type _ra82f30f9aLoop struct {
	id        int
	breakLoop bool
}

func _ra82f30f9aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra82f30f9aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra82f30f9aReturn {
		panic(value)
	}
}
func _ra82f30f9aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra82f30f9aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra82f30f9aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra82f30f9aLoop)
	if !_ra82f30f9aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra82f30f9aLoopMatches(signal _ra82f30f9aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra82f30f9aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra82f30f9aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
