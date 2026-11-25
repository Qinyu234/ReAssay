package bash

import "testing"

func (__ractx *_ra48c277acCtx) _ra48c277acLoop4() {
	__ractx._ra48c277acStep5()
	__ractx._ra48c277acIf6()
	__ractx._ra48c277acIf10()
}
func (__ractx *_ra48c277acCtx) _ra48c277acRange2() {
	__ractx._ra48c277acRangeValue3()
	for _, __ractx.v2 = range __ractx.t6 {
		if _ra48c277acRunLoop(1, func() {
			__ractx._ra48c277acLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra48c277acCtx) execute() {
	__ractx._ra48c277acStep1()
	__ractx._ra48c277acRange2()
}

var _ra48c277acReturn = &struct{}{}

type _ra48c277acLoop struct {
	id        int
	breakLoop bool
}

func _ra48c277acRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra48c277acRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra48c277acReturn {
		panic(value)
	}
}
func _ra48c277acRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra48c277acRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra48c277acRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra48c277acLoop)
	if !_ra48c277acLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra48c277acLoopMatches(signal _ra48c277acLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra48c277acAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra48c277acAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAtomEffects(t *testing.T) {
	__ractx := &_rad3fa8785Ctx{v0: t}
	defer func() {
		value := recover()
		_rad3fa8785RecoverReturn(value)
	}()
	defer func() {
		_rad3fa8785RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}
