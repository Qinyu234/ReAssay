package bash

import (
	"reassay/world"
	"testing"
)

var _rad65fe257Return = &struct{}{}

type _rad65fe257Loop struct {
	id        int
	breakLoop bool
}

func _rad65fe257RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad65fe257RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad65fe257Return {
		panic(value)
	}
}
func _rad65fe257RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad65fe257RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad65fe257RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad65fe257Loop)
	if !_rad65fe257LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad65fe257LoopMatches(signal _rad65fe257Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rad65fe257All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rad65fe257Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCdRejectsMissingComponentBeforeDotDot(t *testing.T) {
	__ractx := &_rab151cb7aCtx{v0: t}
	defer func() {
		value := recover()
		_rab151cb7aRecoverReturn(value)
	}()
	defer func() {
		_rab151cb7aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab151cb7aCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     Mount
	v4     string
	defers []func()
}

func (__ractx *_rab151cb7aCtx) _rab151cb7aStep1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aStep5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aThen4() {
	__ractx._rab151cb7aStep5()
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aIf2() {
	if __ractx._rab151cb7aCond3() {
		__ractx._rab151cb7aThen4()
	}
}
