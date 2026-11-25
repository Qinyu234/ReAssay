package filesystem

import (
	"context"
	"strings"
)

func (__ractx *_rab4056c77Ctx) _rab4056c77Step2() {
	__ractx.v3 = runScript(__ractx.v0, __ractx.v1, "pwd")
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Cond4() bool {
	return __ractx.v3.Output != __ractx.v4
}
func (__ractx *_rab4056c77Ctx) _rab4056c77IfInit5() {
	__ractx.v4 = testMount().Path() + "\n"
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Step7() {
	__ractx.v0.Fatalf("pwd = %q, want %q", __ractx.v3.Output, __ractx.v4)
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Then6() {
	__ractx._rab4056c77Step7()
}
func (__ractx *_rab4056c77Ctx) _rab4056c77If3() {
	__ractx._rab4056c77IfInit5()
	if __ractx._rab4056c77Cond4() {
		__ractx._rab4056c77Then6()
	}
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Cond9() bool {
	return __ractx.v3.Cwd != testMount().Path()
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Step11() {
	__ractx.v0.Fatalf("cwd = %q, want %q", __ractx.v3.Cwd, testMount().Path())
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Then10() {
	__ractx._rab4056c77Step11()
}
func (__ractx *_rab4056c77Ctx) _rab4056c77If8() {
	if __ractx._rab4056c77Cond9() {
		__ractx._rab4056c77Then10()
	}
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Cond13() bool {
	return strings.Contains(__ractx.v3.Output, __ractx.v2.Root())
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Step15() {
	__ractx.v0.Fatalf("pwd leaked the host root %q: %q", __ractx.v2.Root(), __ractx.v3.Output)
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Then14() {
	__ractx._rab4056c77Step15()
}
func (__ractx *_rab4056c77Ctx) _rab4056c77If12() {
	if __ractx._rab4056c77Cond13() {
		__ractx._rab4056c77Then14()
	}
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Cond17() bool {
	return __ractx.v5.Err == nil
}
func (__ractx *_rab4056c77Ctx) _rab4056c77IfInit18() {
	__ractx.v5 = __ractx.v1.Run(context.Background(), "cat nope.txt", "")
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Step20() {
	__ractx.v0.Fatal("cat of a missing file succeeded")
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Then19() {
	__ractx._rab4056c77Step20()
}
func (__ractx *_rab4056c77Ctx) _rab4056c77If16() {
	__ractx._rab4056c77IfInit18()
	if __ractx._rab4056c77Cond17() {
		__ractx._rab4056c77Then19()
		return
	} else {
		__ractx._rab4056c77Else21()
	}
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Cond23() bool {
	return strings.Contains(__ractx.v5.Err.Error(), __ractx.v2.Root())
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Step25() {
	__ractx.v0.Fatalf("error leaked the host root: %v", __ractx.v5.Err)
}
func (__ractx *_rab4056c77Ctx) _rab4056c77Then24() {
	__ractx._rab4056c77Step25()
}
