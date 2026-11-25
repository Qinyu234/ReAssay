package bash

import (
	"reassay/world"
	"strings"
)

func (__ractx *_rab45e3b99Ctx) _rab45e3b99Cond15() bool {
	return strings.TrimSpace(__ractx.v1.dirty) != ""
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Step17() {
	__ractx.v5 = "the worktree was dirty before the run: git reset --hard woul" +
		"d also wipe those uncommitted changes; stash or back them up" + " before compensating"
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Then16() {
	__ractx._rab45e3b99Step17()
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99If14() {
	if __ractx._rab45e3b99Cond15() {
		__ractx._rab45e3b99Then16()
	}
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Step18() {
	__ractx.v6 = __ractx.v2.head
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Cond20() bool {
	return __ractx.v6 == ""
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Step22() {
	__ractx.v6 = __ractx.v1.head
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Then21() {
	__ractx._rab45e3b99Step22()
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99If19() {
	if __ractx._rab45e3b99Cond20() {
		__ractx._rab45e3b99Then21()
	}
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Cond24() bool {
	return __ractx.v6 == ""
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Step26() {
	__ractx.v6 = "index/worktree"
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99Then25() {
	__ractx._rab45e3b99Step26()
}
func (__ractx *_rab45e3b99Ctx) _rab45e3b99If23() {
	if __ractx._rab45e3b99Cond24() {
		__ractx._rab45e3b99Then25()
	}
}
func (__ractx *_rab45e3b99Ctx) execute() {
	__ractx._rab45e3b99Step1()
	__ractx._rab45e3b99Switch2()
	__ractx._rab45e3b99Step13()
	__ractx._rab45e3b99If14()
	__ractx._rab45e3b99Step18()
	__ractx._rab45e3b99If19()
	__ractx._rab45e3b99If23()
	{
		__ractx.t3 = world.Effect{Tier: 1, Resource: "git",
			Identity: __ractx.v6, Before: __ractx.v1.head, After: __ractx.v2.head, Compensation: __ractx.v4, Why: __ractx.v5}
		panic(_rab45e3b99Return)
	}
}

var _rab45e3b99Return = &struct{}{}

type _rab45e3b99Loop struct {
	id        int
	breakLoop bool
}

func _rab45e3b99RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab45e3b99RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab45e3b99Return {
		panic(value)
	}
}
func _rab45e3b99RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab45e3b99RecoverLoop(id, recover())
	}()
	fn()
	return
}
