package bash

import (
	"reassay/world"
	"testing"
)

func (__ractx *_ra17672717Ctx) _ra17672717If16() {
	if __ractx._ra17672717Cond17() {
		__ractx._ra17672717Then18()
	}
}
func (__ractx *_ra17672717Ctx) execute() {
	__ractx._ra17672717Step1()
	__ractx._ra17672717Step2()
	__ractx._ra17672717If3()
	__ractx._ra17672717Step7()
	__ractx._ra17672717If8()
	__ractx._ra17672717If12()
	__ractx._ra17672717If16()
}

var _ra17672717Return = &struct{}{}

type _ra17672717Loop struct {
	id        int
	breakLoop bool
}

func _ra17672717RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra17672717RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra17672717Return {
		panic(value)
	}
}
func _ra17672717RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra17672717RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra17672717RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra17672717Loop)
	if !_ra17672717LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra17672717LoopMatches(signal _ra17672717Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra17672717All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra17672717Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEffectForCurlIsTier2(t *testing.T) {
	__ractx := &_ra3f1abda8Ctx{v0: t}
	defer func() {
		value := recover()
		_ra3f1abda8RecoverReturn(value)
	}()
	defer func() {
		_ra3f1abda8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3f1abda8Ctx struct {
	v0     *testing.T
	v1     []string
	v2     []world.Effect
	v3     world.Effect
	defers []func()
}

func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Step1() {
	__ractx.v1 = []string{"curl", "-X", "POST", "https://example.test/x"}
}
func (__ractx *_ra3f1abda8Ctx) _ra3f1abda8Step2() {
	__ractx.v2 = effectFor("curl", __ractx.v1, ".", resourceState{valid: true}, resourceState{valid: true})
}
