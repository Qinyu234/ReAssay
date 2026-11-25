package bash

import "strings"

func (__ractx *_rafaf2da23Ctx) _rafaf2da23Step11() {
	__ractx.v0.Fatalf("pwd = %q, want %q", __ractx.v3, __ractx.v2.Path()+"\n")
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Then10() {
	__ractx._rafaf2da23Step11()
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23If8() {
	if __ractx._rafaf2da23Cond9() {
		__ractx._rafaf2da23Then10()
	}
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Cond13() bool {
	return __ractx.v4 != __ractx.v2.Path()
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Step15() {
	__ractx.v0.Fatalf("cwd = %q, want %q", __ractx.v4, __ractx.v2.Path())
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Then14() {
	__ractx._rafaf2da23Step15()
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23If12() {
	if __ractx._rafaf2da23Cond13() {
		__ractx._rafaf2da23Then14()
	}
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Cond17() bool {
	return strings.Contains(__ractx.v3, __ractx.v1.Root())
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Step19() {
	__ractx.v0.Fatalf("pwd leaked the host root %q: %q", __ractx.v1.Root(), __ractx.v3)
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23Then18() {
	__ractx._rafaf2da23Step19()
}
func (__ractx *_rafaf2da23Ctx) _rafaf2da23If16() {
	if __ractx._rafaf2da23Cond17() {
		__ractx._rafaf2da23Then18()
	}
}
func (__ractx *_rafaf2da23Ctx) execute() {
	__ractx._rafaf2da23Step1()
	__ractx._rafaf2da23Step2()
	__ractx._rafaf2da23Step3()
	__ractx._rafaf2da23If4()
	__ractx._rafaf2da23If8()
	__ractx._rafaf2da23If12()
	__ractx._rafaf2da23If16()
}

var _rafaf2da23Return = &struct{}{}

type _rafaf2da23Loop struct {
	id        int
	breakLoop bool
}

func _rafaf2da23RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafaf2da23RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafaf2da23Return {
		panic(value)
	}
}
func _rafaf2da23RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafaf2da23RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rafaf2da23RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rafaf2da23Loop)
	if !_rafaf2da23LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rafaf2da23LoopMatches(signal _rafaf2da23Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
