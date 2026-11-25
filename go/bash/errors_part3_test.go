package bash

import "strings"

func (__ractx *_raccb94b9aCtx) _raccb94b9aIf12() {
	if __ractx._raccb94b9aCond13() {
		__ractx._raccb94b9aThen14()
	}
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aCond17() bool {
	return !strings.Contains(__ractx.v6, __ractx.v3.Path()+"/a.go")
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep19() {
	__ractx.v0.Fatalf("output does not contain virtual path %q: %q", __ractx.v3.Path()+"/a.go", __ractx.v6)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aThen18() {
	__ractx._raccb94b9aStep19()
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aIf16() {
	if __ractx._raccb94b9aCond17() {
		__ractx._raccb94b9aThen18()
	}
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aLoop9() {
	__ractx._raccb94b9aStep10()
	__ractx._raccb94b9aStep11()
	__ractx._raccb94b9aIf12()
	__ractx._raccb94b9aIf16()
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aRange7() {
	__ractx._raccb94b9aRangeValue8()
	for _, __ractx.v4 = range __ractx.t14 {
		if _raccb94b9aRunLoop(1, func() {
			__ractx._raccb94b9aLoop9()
		}) {
			return
		}
	}
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep20() {
	__ractx.v7 = strings.ToUpper(__ractx.v1.Root())
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep21() {
	__ractx.v8 = HideHostRootText(__ractx.v1, __ractx.v3, __ractx.v7+`\a.go`)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aCond23() bool {
	return strings.Contains(__ractx.v8, __ractx.v7)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep25() {
	__ractx.v0.Fatalf("uppercase form was not replaced: %q", __ractx.v8)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aThen24() {
	__ractx._raccb94b9aStep25()
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aIf22() {
	if __ractx._raccb94b9aCond23() {
		__ractx._raccb94b9aThen24()
	}
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aCond27() bool {
	return !strings.Contains(__ractx.v8, __ractx.v3.Path()+"/a.go")
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep29() {
	__ractx.v0.Fatalf("uppercase form was not replaced with a virtual path: %q", __ractx.v8)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aThen28() {
	__ractx._raccb94b9aStep29()
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aIf26() {
	if __ractx._raccb94b9aCond27() {
		__ractx._raccb94b9aThen28()
	}
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep30() {
	__ractx.v9 = "nothing to hide here\n"
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aCond32() bool {
	return __ractx.v10 != __ractx.v9
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aIfInit33() {
	__ractx.v10 = HideHostRootText(__ractx.v1, __ractx.v3, __ractx.v9)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aStep35() {
	__ractx.v0.Fatalf("unrelated text was modified: %q -> %q", __ractx.v9, __ractx.v10)
}
func (__ractx *_raccb94b9aCtx) _raccb94b9aThen34() {
	__ractx._raccb94b9aStep35()
}
