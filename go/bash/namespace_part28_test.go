package bash

import "errors"

func (__ractx *_rab151cb7aCtx) _rab151cb7aStep6() {
	__ractx.v3 = testMount()
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aStep7() {
	_, __ractx.v4, _, __ractx.v2 = runNamespace(__ractx.v0, __ractx.v1, __ractx.v3, __ractx.v3.Path(), "cd nope/..")
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aCond9() bool {
	return __ractx.v2 == nil
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aStep11() {
	__ractx.v0.Fatalf("cd nope/.. succeeded, cwd = %q", __ractx.v4)
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aThen10() {
	__ractx._rab151cb7aStep11()
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aIf8() {
	if __ractx._rab151cb7aCond9() {
		__ractx._rab151cb7aThen10()
	}
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aCond13() bool {
	return !errors.Is(__ractx.v2, ErrNotExist)
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aStep15() {
	__ractx.v0.Fatalf("error should be ENOENT, got %v", __ractx.v2)
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aThen14() {
	__ractx._rab151cb7aStep15()
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aIf12() {
	if __ractx._rab151cb7aCond13() {
		__ractx._rab151cb7aThen14()
	}
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aCond17() bool {
	return __ractx.v4 != __ractx.v3.Path()
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aStep19() {
	__ractx.v0.Fatalf("a failed cd must not move the view: %q", __ractx.v4)
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aThen18() {
	__ractx._rab151cb7aStep19()
}
func (__ractx *_rab151cb7aCtx) _rab151cb7aIf16() {
	if __ractx._rab151cb7aCond17() {
		__ractx._rab151cb7aThen18()
	}
}
func (__ractx *_rab151cb7aCtx) execute() {
	__ractx._rab151cb7aStep1()
	__ractx._rab151cb7aIf2()
	__ractx._rab151cb7aStep6()
	__ractx._rab151cb7aStep7()
	__ractx._rab151cb7aIf8()
	__ractx._rab151cb7aIf12()
	__ractx._rab151cb7aIf16()
}

var _rab151cb7aReturn = &struct{}{}

type _rab151cb7aLoop struct {
	id        int
	breakLoop bool
}

func _rab151cb7aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab151cb7aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab151cb7aReturn {
		panic(value)
	}
}
func _rab151cb7aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab151cb7aRecoverLoop(id, recover())
	}()
	fn()
	return
}
