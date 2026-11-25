package main

import (
	"bytes"
	"reassay/store"
)

func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02If21() {
	__ractx._rac2ab4a02IfInit23()
	if __ractx._rac2ab4a02Cond22() {
		__ractx._rac2ab4a02Then24()
	}
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Cond27() bool {
	return __ractx.v7.Seq != 0 || __ractx.v7.Content != "question"
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Step29() {
	__ractx.v0.Fatalf("event line is wrong: %+v", __ractx.v7)
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02Then28() {
	__ractx._rac2ab4a02Step29()
}
func (__ractx *_rac2ab4a02Ctx) _rac2ab4a02If26() {
	if __ractx._rac2ab4a02Cond27() {
		__ractx._rac2ab4a02Then28()
	}
}
func (__ractx *_rac2ab4a02Ctx) execute() {
	__ractx._rac2ab4a02Step1()
	{
		__ractx.v2 = *new(bytes.Buffer)
	}
	__ractx._rac2ab4a02If2()
	__ractx._rac2ab4a02Step7()
	__ractx._rac2ab4a02If8()
	{
		__ractx.v5 = *new(store.Header)
	}
	__ractx._rac2ab4a02If12()
	__ractx._rac2ab4a02If17()
	{
		__ractx.v7 = *new(store.Event)
	}
	__ractx._rac2ab4a02If21()
	__ractx._rac2ab4a02If26()
}

var _rac2ab4a02Return = &struct{}{}

type _rac2ab4a02Loop struct {
	id        int
	breakLoop bool
}

func _rac2ab4a02RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac2ab4a02RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac2ab4a02Return {
		panic(value)
	}
}
func _rac2ab4a02RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac2ab4a02RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac2ab4a02RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac2ab4a02Loop)
	if !_rac2ab4a02LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac2ab4a02LoopMatches(signal _rac2ab4a02Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac2ab4a02All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rac2ab4a02Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
