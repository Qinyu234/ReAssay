package main

import "testing"

func (__ractx *_ra673af74aCtx) _ra673af74aThen17() {
	__ractx._ra673af74aStep18()
}
func (__ractx *_ra673af74aCtx) _ra673af74aIf15() {
	if __ractx._ra673af74aCond16() {
		__ractx._ra673af74aThen17()
	}
}
func (__ractx *_ra673af74aCtx) execute() {
	__ractx._ra673af74aStep1()
	__ractx._ra673af74aStep2()
	__ractx._ra673af74aStep3()
	__ractx._ra673af74aStep4()
	__ractx._ra673af74aRange5()
	__ractx._ra673af74aStep14()
	__ractx._ra673af74aIf15()
}

var _ra673af74aReturn = &struct{}{}

type _ra673af74aLoop struct {
	id        int
	breakLoop bool
}

func _ra673af74aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra673af74aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra673af74aReturn {
		panic(value)
	}
}
func _ra673af74aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra673af74aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra673af74aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra673af74aLoop)
	if !_ra673af74aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra673af74aLoopMatches(signal _ra673af74aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra673af74aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra673af74aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestToEventsPlacesReadsBetweenCallAndResult(t *testing.T) {
	__ractx := &_ra3415f256Ctx{v0: t}
	defer func() {
		value := recover()
		_ra3415f256RecoverReturn(value)
	}()
	defer func() {
		_ra3415f256RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
