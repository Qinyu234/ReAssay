package bash

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra3f1abda8Ctx) execute() {
	__ractx._ra3f1abda8Step1()
	__ractx._ra3f1abda8Step2()
	__ractx._ra3f1abda8If3()
	__ractx._ra3f1abda8Step7()
	__ractx._ra3f1abda8If8()
	__ractx._ra3f1abda8If12()
	__ractx._ra3f1abda8If16()
	__ractx._ra3f1abda8If20()
}

var _ra3f1abda8Return = &struct{}{}

type _ra3f1abda8Loop struct {
	id        int
	breakLoop bool
}

func _ra3f1abda8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3f1abda8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3f1abda8Return {
		panic(value)
	}
}
func _ra3f1abda8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3f1abda8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3f1abda8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3f1abda8Loop)
	if !_ra3f1abda8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3f1abda8LoopMatches(signal _ra3f1abda8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3f1abda8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3f1abda8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEffectForGitPushIsTier2(t *testing.T) {
	__ractx := &_rac1cca1d7Ctx{v0: t}
	defer func() {
		value := recover()
		_rac1cca1d7RecoverReturn(value)
	}()
	defer func() {
		_rac1cca1d7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac1cca1d7Ctx struct {
	v0     *testing.T
	v1     resourceState
	v2     []world.Effect
	defers []func()
}

func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Step1() {
	__ractx.v1 = resourceState{valid: true, head: "head", dirty: ""}
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Step2() {
	__ractx.v2 = effectFor("git", []string{"git", "push", "origin", "main"}, ".", __ractx.v1, __ractx.v1)
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Cond4() bool {
	return len(__ractx.v2) != 1
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Step6() {
	__ractx.v0.Fatalf("effects = %+v, want one push effect", __ractx.v2)
}
