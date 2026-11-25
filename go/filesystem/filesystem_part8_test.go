package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

type _ra29a14dfCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     Reply
	v4     bool
	defers []func()
}

func (__ractx *_ra29a14dfCtx) _ra29a14dfStep1() {
	__ractx.v1, __ractx.v2, _ = newManager(__ractx.v0, nil)
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfStep2() {
	__ractx.v3 = __ractx.v1.Run(context.Background(), "cat missing.txt && echo reached > out.txt", "")
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfCond4() bool {
	return __ractx.v3.Exit == 0
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfStep6() {
	__ractx.v0.Fatal("&& continued past a failure")
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfThen5() {
	__ractx._ra29a14dfStep6()
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfIf3() {
	if __ractx._ra29a14dfCond4() {
		__ractx._ra29a14dfThen5()
	}
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfCond8() bool {
	return __ractx.v4
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfIfInit9() {
	__ractx.v4, _ = __ractx.v2.ExistsFile("out.txt")
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfStep11() {
	__ractx.v0.Fatal("the second stage ran despite the failure")
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfThen10() {
	__ractx._ra29a14dfStep11()
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfIf7() {
	__ractx._ra29a14dfIfInit9()
	if __ractx._ra29a14dfCond8() {
		__ractx._ra29a14dfThen10()
	}
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfCond13() bool {
	return len(__ractx.v3.Atoms) != 2 || !__ractx.v3.Atoms[1].Skipped
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfStep15() {
	__ractx.v0.Fatalf("atoms = %+v", __ractx.v3.Atoms)
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfThen14() {
	__ractx._ra29a14dfStep15()
}
func (__ractx *_ra29a14dfCtx) _ra29a14dfIf12() {
	if __ractx._ra29a14dfCond13() {
		__ractx._ra29a14dfThen14()
	}
}
func (__ractx *_ra29a14dfCtx) execute() {
	__ractx._ra29a14dfStep1()
	__ractx._ra29a14dfStep2()
	__ractx._ra29a14dfIf3()
	__ractx._ra29a14dfIf7()
	__ractx._ra29a14dfIf12()
}

var _ra29a14dfReturn = &struct{}{}

type _ra29a14dfLoop struct {
	id        int
	breakLoop bool
}

func _ra29a14dfRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra29a14dfRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra29a14dfReturn {
		panic(value)
	}
}
