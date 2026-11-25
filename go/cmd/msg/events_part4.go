package main

import (
	"reassay/agent"
	"reassay/filesystem"
	"reassay/store"
)

func appendToolSideEvents(out []store.Event, call string, res agent.Result, parent *string) (result1 []store.Event) {
	__ractx := &_ra1ab9de36Ctx{v0: out, v1: call, v2: res, v3: parent}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra1ab9de36RecoverReturn(value)
	}()
	defer func() {
		_ra1ab9de36RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra1ab9de36Ctx struct {
	v0     []store.Event
	v1     string
	v2     agent.Result
	v3     *string
	t4     []store.Event
	v5     store.Event
	v6     filesystem.Read
	v7     *store.ReadRef
	v8     store.Event
	defers []func()
	t10    []filesystem.Read
}

func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Cond2() bool {
	return len(__ractx.v2.Todo) > 0
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Step4() {
	__ractx.v5 = store.Event{Type: "todo", Dir: "in", ID: store.NewID(), Parent: *__ractx.v3, Items: __ractx.v2.Todo}
	*__ractx.v3 = __ractx.v5.ID
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Step5() {
	__ractx.v0 = append(__ractx.v0, __ractx.v5)
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Then3() {
	__ractx._ra1ab9de36Step4()
	__ractx._ra1ab9de36Step5()
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36If1() {
	if __ractx._ra1ab9de36Cond2() {
		__ractx._ra1ab9de36Then3()
	}
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36RangeValue7() {
	__ractx.t10 = __ractx.v2.Reads
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Step9() {
	__ractx.v7 = readRef(__ractx.v6)
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Cond11() bool {
	return __ractx.v7.Call == ""
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Step13() {
	__ractx.v7.Call = __ractx.v1
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Then12() {
	__ractx._ra1ab9de36Step13()
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36If10() {
	if __ractx._ra1ab9de36Cond11() {
		__ractx._ra1ab9de36Then12()
	}
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Step14() {
	__ractx.v8 = store.Event{Type: "read", Dir: "out", ID: store.NewID(), Parent: *__ractx.v3, Read: __ractx.v7}
	*__ractx.v3 = __ractx.v8.ID
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Step15() {
	__ractx.v0 = append(__ractx.v0, __ractx.v8)
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Loop8() {
	__ractx._ra1ab9de36Step9()
	__ractx._ra1ab9de36If10()
	__ractx._ra1ab9de36Step14()
	__ractx._ra1ab9de36Step15()
}
func (__ractx *_ra1ab9de36Ctx) _ra1ab9de36Range6() {
	__ractx._ra1ab9de36RangeValue7()
	for _, __ractx.v6 = range __ractx.t10 {
		if _ra1ab9de36RunLoop(1, func() {
			__ractx._ra1ab9de36Loop8()
		}) {
			return
		}
	}
}
