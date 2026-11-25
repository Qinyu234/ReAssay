package bash

import (
	"reassay/world"
	"testing"
)

type _ra394ef510Loop struct {
	id        int
	breakLoop bool
}

func _ra394ef510RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra394ef510RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra394ef510Return {
		panic(value)
	}
}
func _ra394ef510RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra394ef510RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra394ef510RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra394ef510Loop)
	if !_ra394ef510LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra394ef510LoopMatches(signal _ra394ef510Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra394ef510All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra394ef510Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestGuardAllowsExternalWhenStateIsStable(t *testing.T) {
	__ractx := &_raedc44319Ctx{v0: t}
	defer func() {
		value := recover()
		_raedc44319RecoverReturn(value)
	}()
	defer func() {
		_raedc44319RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raedc44319Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     int
	v4     []world.Pair
	defers []func()
}

func (__ractx *_raedc44319Ctx) _raedc44319Step1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_raedc44319Ctx) _raedc44319Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raedc44319Ctx) _raedc44319Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raedc44319Ctx) _raedc44319Then4() {
	__ractx._raedc44319Step5()
}
func (__ractx *_raedc44319Ctx) _raedc44319If2() {
	if __ractx._raedc44319Cond3() {
		__ractx._raedc44319Then4()
	}
}
