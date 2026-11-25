package filesystem

import (
	"reassay/bash"
	"strings"
)

func (__ractx *_rae09be054Ctx) _rae09be054Step11() {
	__ractx.v4 = []bash.Mount{{}, {Owner: "alice"}, {Project: "proj"},
		{Owner: "alice", Project: ".."}, {Owner: "a/b", Project: "proj"}}
}
func (__ractx *_rae09be054Ctx) _rae09be054RangeValue13() {
	__ractx.t10 = __ractx.v4
}
func (__ractx *_rae09be054Ctx) _rae09be054Step15() {
	__ractx.v6, __ractx.v7 = New(__ractx.v1, __ractx.v3, __ractx.v5)
}
func (__ractx *_rae09be054Ctx) _rae09be054Cond17() bool {
	return __ractx.v7 == nil
}
func (__ractx *_rae09be054Ctx) _rae09be054Step19() {
	__ractx.v0.Errorf("mount %+v was accepted", __ractx.v5)
}
func (__ractx *_rae09be054Ctx) _rae09be054Then18() {
	__ractx._rae09be054Step19()
	panic(_rae09be054Loop{id: 1, breakLoop: false})
}
func (__ractx *_rae09be054Ctx) _rae09be054If16() {
	if __ractx._rae09be054Cond17() {
		__ractx._rae09be054Then18()
	}
}
func (__ractx *_rae09be054Ctx) _rae09be054Cond21() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rae09be054Ctx) _rae09be054Step23() {
	__ractx.v0.Errorf("mount %+v returned a manager alongside the error", __ractx.v5)
}
func (__ractx *_rae09be054Ctx) _rae09be054Then22() {
	__ractx._rae09be054Step23()
}
func (__ractx *_rae09be054Ctx) _rae09be054If20() {
	if __ractx._rae09be054Cond21() {
		__ractx._rae09be054Then22()
	}
}
func (__ractx *_rae09be054Ctx) _rae09be054RangeValue25() {
	__ractx.t11 = []string{"owner", "project"}
}
func (__ractx *_rae09be054Ctx) _rae09be054Cond28() bool {
	return !strings.Contains(__ractx.v7.Error(), __ractx.v8)
}
func (__ractx *_rae09be054Ctx) _rae09be054Step30() {
	__ractx.v0.Errorf("mount %+v error = %v, want it to mention %q", __ractx.v5, __ractx.v7, __ractx.v8)
}
func (__ractx *_rae09be054Ctx) _rae09be054Then29() {
	__ractx._rae09be054Step30()
}
func (__ractx *_rae09be054Ctx) _rae09be054If27() {
	if __ractx._rae09be054Cond28() {
		__ractx._rae09be054Then29()
	}
}
func (__ractx *_rae09be054Ctx) _rae09be054Loop26() {
	__ractx._rae09be054If27()
}
func (__ractx *_rae09be054Ctx) _rae09be054Range24() {
	__ractx._rae09be054RangeValue25()
	for _, __ractx.v8 = range __ractx.t11 {
		if _rae09be054RunLoop(2, func() {
			__ractx._rae09be054Loop26()
		}) {
			return
		}
	}
}
func (__ractx *_rae09be054Ctx) _rae09be054Loop14() {
	__ractx._rae09be054Step15()
	__ractx._rae09be054If16()
	__ractx._rae09be054If20()
	__ractx._rae09be054Range24()
}
