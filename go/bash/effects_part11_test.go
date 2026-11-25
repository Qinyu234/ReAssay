package bash

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra9ad1237bCtx) _ra9ad1237bStep19() {
	__ractx.v0.Fatalf("recorded %d effects despite seeing no repository: %+v", len(__ractx.v4), __ractx.v4)
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bThen18() {
	__ractx._ra9ad1237bStep19()
}
func (__ractx *_ra9ad1237bCtx) _ra9ad1237bIf16() {
	if __ractx._ra9ad1237bCond17() {
		__ractx._ra9ad1237bThen18()
	}
}
func (__ractx *_ra9ad1237bCtx) execute() {
	__ractx._ra9ad1237bStep1()
	__ractx._ra9ad1237bStep2()
	__ractx._ra9ad1237bIf3()
	__ractx._ra9ad1237bStep7()
	__ractx._ra9ad1237bIf8()
	__ractx._ra9ad1237bIf12()
	__ractx._ra9ad1237bIf16()
}

var _ra9ad1237bReturn = &struct{}{}

type _ra9ad1237bLoop struct {
	id        int
	breakLoop bool
}

func _ra9ad1237bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9ad1237bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9ad1237bReturn {
		panic(value)
	}
}
func _ra9ad1237bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9ad1237bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9ad1237bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9ad1237bLoop)
	if !_ra9ad1237bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9ad1237bLoopMatches(signal _ra9ad1237bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9ad1237bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9ad1237bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEffectForGitDirtyWarns(t *testing.T) {
	__ractx := &_rac2a90b18Ctx{v0: t}
	defer func() {
		value := recover()
		_rac2a90b18RecoverReturn(value)
	}()
	defer func() {
		_rac2a90b18RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac2a90b18Ctx struct {
	v0     *testing.T
	v1     resourceState
	v2     resourceState
	v3     []world.Effect
	defers []func()
}
