package bash

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra59407b54Ctx) execute() {
	__ractx._ra59407b54Step1()
	__ractx._ra59407b54If2()
	__ractx._ra59407b54Step6()
	__ractx._ra59407b54If7()
	__ractx._ra59407b54If11()
	__ractx._ra59407b54If15()
	__ractx._ra59407b54If19()
	__ractx._ra59407b54If24()
}

var _ra59407b54Return = &struct{}{}

type _ra59407b54Loop struct {
	id        int
	breakLoop bool
}

func _ra59407b54RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra59407b54RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra59407b54Return {
		panic(value)
	}
}
func _ra59407b54RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra59407b54RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra59407b54RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra59407b54Loop)
	if !_ra59407b54LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra59407b54LoopMatches(signal _ra59407b54Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra59407b54All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra59407b54Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCpNeedsExistingParent(t *testing.T) {
	__ractx := &_ra9726480aCtx{v0: t}
	defer func() {
		value := recover()
		_ra9726480aRecoverReturn(value)
	}()
	defer func() {
		_ra9726480aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9726480aCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     error
	v4     int
	v5     []world.Pair
	v6     bool
	v7     []string
	defers []func()
}

func (__ractx *_ra9726480aCtx) _ra9726480aStep1() {
	__ractx.v1, __ractx.v2 = world.Open(__ractx.v0.TempDir())
}
func (__ractx *_ra9726480aCtx) _ra9726480aCond3() bool {
	return __ractx.v2 != nil
}
