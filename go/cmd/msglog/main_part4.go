package main

import (
	"encoding/json"
	"io"
	"reassay/store"
)

func _ra38fd3808Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func writeJSONL(w io.Writer, session *store.Session) (result1 error) {
	__ractx := &_rabb025cf6Ctx{v0: w, v1: session}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rabb025cf6RecoverReturn(value)
	}()
	defer func() {
		_rabb025cf6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabb025cf6Ctx struct {
	v0     io.Writer
	v1     *store.Session
	t2     error
	v3     *json.Encoder
	v4     error
	v5     store.Event
	v6     error
	defers []func()
	t8     []store.Event
}

func (__ractx *_rabb025cf6Ctx) _rabb025cf6Step1() {
	__ractx.v3 = json.NewEncoder(__ractx.v0)
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6IfInit4() {
	__ractx.v4 = __ractx.v3.Encode(__ractx.v1.Header)
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6Then5() {
	{
		__ractx.t2 = __ractx.v4
		panic(_rabb025cf6Return)
	}
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6If2() {
	__ractx._rabb025cf6IfInit4()
	if __ractx._rabb025cf6Cond3() {
		__ractx._rabb025cf6Then5()
	}
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6RangeValue7() {
	__ractx.t8 = __ractx.v1.Events
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6Cond10() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6IfInit11() {
	__ractx.v6 = __ractx.v3.Encode(__ractx.v5)
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6Then12() {
	{
		__ractx.t2 = __ractx.v6
		panic(_rabb025cf6Return)
	}
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6If9() {
	__ractx._rabb025cf6IfInit11()
	if __ractx._rabb025cf6Cond10() {
		__ractx._rabb025cf6Then12()
	}
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6Loop8() {
	__ractx._rabb025cf6If9()
}
func (__ractx *_rabb025cf6Ctx) _rabb025cf6Range6() {
	__ractx._rabb025cf6RangeValue7()
	for _, __ractx.v5 = range __ractx.t8 {
		if _rabb025cf6RunLoop(1, func() {
			__ractx._rabb025cf6Loop8()
		}) {
			return
		}
	}
}
