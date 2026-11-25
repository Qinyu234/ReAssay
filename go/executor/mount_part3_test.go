package executor

import (
	"reassay/bash"
	"testing"
)

type _rad2f00a33Ctx struct {
	v0     *testing.T
	v1     bash.Mount
	v2     error
	defers []func()
}

func (__ractx *_rad2f00a33Ctx) _rad2f00a33Step1() {
	__ractx.v1, __ractx.v2 = resolveMount("alice", "proj", __ractx.v0.TempDir())
}
func (__ractx *_rad2f00a33Ctx) _rad2f00a33Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rad2f00a33Ctx) _rad2f00a33Step5() {
	__ractx.v0.Fatalf("resolve explicit mount: %v", __ractx.v2)
}
func (__ractx *_rad2f00a33Ctx) _rad2f00a33Then4() {
	__ractx._rad2f00a33Step5()
}
func (__ractx *_rad2f00a33Ctx) _rad2f00a33If2() {
	if __ractx._rad2f00a33Cond3() {
		__ractx._rad2f00a33Then4()
	}
}
func (__ractx *_rad2f00a33Ctx) _rad2f00a33Cond7() bool {
	return __ractx.v1.Owner != "alice" || __ractx.v1.Project != "proj"
}
func (__ractx *_rad2f00a33Ctx) _rad2f00a33Step9() {
	__ractx.v0.Fatalf("mount = %+v", __ractx.v1)
}
func (__ractx *_rad2f00a33Ctx) _rad2f00a33Then8() {
	__ractx._rad2f00a33Step9()
}
func (__ractx *_rad2f00a33Ctx) _rad2f00a33If6() {
	if __ractx._rad2f00a33Cond7() {
		__ractx._rad2f00a33Then8()
	}
}
func (__ractx *_rad2f00a33Ctx) execute() {
	__ractx._rad2f00a33Step1()
	__ractx._rad2f00a33If2()
	__ractx._rad2f00a33If6()
}

var _rad2f00a33Return = &struct{}{}

type _rad2f00a33Loop struct {
	id        int
	breakLoop bool
}

func _rad2f00a33RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad2f00a33RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad2f00a33Return {
		panic(value)
	}
}
func _rad2f00a33RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad2f00a33RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad2f00a33RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad2f00a33Loop)
	if !_rad2f00a33LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad2f00a33LoopMatches(signal _rad2f00a33Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
