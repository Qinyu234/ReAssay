package bash

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra240f056bCtx) _ra240f056bRange4() {
	__ractx._ra240f056bRangeValue5()
	for _, __ractx.v4 = range __ractx.t9 {
		if _ra240f056bRunLoop(1, func() {
			__ractx._ra240f056bLoop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra240f056bCtx) execute() {
	__ractx._ra240f056bStep1()
	__ractx._ra240f056bStep2()
	__ractx._ra240f056bStep3()
	__ractx._ra240f056bRange4()
}

var _ra240f056bReturn = &struct{}{}

type _ra240f056bLoop struct {
	id        int
	breakLoop bool
}

func _ra240f056bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra240f056bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra240f056bReturn {
		panic(value)
	}
}
func _ra240f056bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra240f056bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra240f056bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra240f056bLoop)
	if !_ra240f056bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra240f056bLoopMatches(signal _ra240f056bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra240f056bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra240f056bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestDotDotBelowMountStaysInVirtualSpace(t *testing.T) {
	__ractx := &_ra8e25f30bCtx{v0: t}
	defer func() {
		value := recover()
		_ra8e25f30bRecoverReturn(value)
	}()
	defer func() {
		_ra8e25f30bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8e25f30bCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     Mount
	v3     error
	v4     error
	v5     error
	v6     string
	v7     error
	defers []func()
}

func (__ractx *_ra8e25f30bCtx) _ra8e25f30bStep1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0, nil)
}
