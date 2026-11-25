package bash

import (
	"reassay/world"
	"strings"
)

func (__ractx *_raee7fd936Ctx) _raee7fd936IfInit10() {
	_, __ractx.v4 = effectKind(__ractx.v3)
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Then11() {
	{
		__ractx.t2 = nil
		panic(_raee7fd936Return)
	}
}
func (__ractx *_raee7fd936Ctx) _raee7fd936If8() {
	__ractx._raee7fd936IfInit10()
	if __ractx._raee7fd936Cond9() {
		__ractx._raee7fd936Then11()
	}
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Cond13() bool {
	return effectReadOnly(__ractx.v3, __ractx.v1)
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Then14() {
	{
		__ractx.t2 = nil
		panic(_raee7fd936Return)
	}
}
func (__ractx *_raee7fd936Ctx) _raee7fd936If12() {
	if __ractx._raee7fd936Cond13() {
		__ractx._raee7fd936Then14()
	}
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Step15() {
	__ractx.v5 = strings.TrimSpace(__ractx.v0)
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Cond17() bool {
	return __ractx.v5 == ""
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Step19() {
	__ractx.v5 = strings.Join(__ractx.v1, " ")
}
func (__ractx *_raee7fd936Ctx) _raee7fd936Then18() {
	__ractx._raee7fd936Step19()
}
func (__ractx *_raee7fd936Ctx) _raee7fd936If16() {
	if __ractx._raee7fd936Cond17() {
		__ractx._raee7fd936Then18()
	}
}
func (__ractx *_raee7fd936Ctx) execute() {
	__ractx._raee7fd936If1()
	__ractx._raee7fd936Step4()
	__ractx._raee7fd936If5()
	__ractx._raee7fd936If8()
	__ractx._raee7fd936If12()
	__ractx._raee7fd936Step15()
	__ractx._raee7fd936If16()
	{
		__ractx.t2 = []world.Op{{Kind: world.KindExtEffect, Path: __ractx.v5}}
		panic(_raee7fd936Return)
	}
}

var _raee7fd936Return = &struct{}{}

type _raee7fd936Loop struct {
	id        int
	breakLoop bool
}

func _raee7fd936RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raee7fd936RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raee7fd936Return {
		panic(value)
	}
}
func _raee7fd936RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raee7fd936RecoverLoop(id, recover())
	}()
	fn()
	return
}
