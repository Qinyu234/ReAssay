package filesystem

import (
	"context"
	"strings"
)

func (__ractx *_rae1713bCtx) _rae1713bIf11() {
	if __ractx._rae1713bCond12() {
		__ractx._rae1713bThen13()
	}
}
func (__ractx *_rae1713bCtx) _rae1713bLoop5() {
	__ractx._rae1713bStep6()
	__ractx._rae1713bIf7()
	__ractx._rae1713bIf11()
}
func (__ractx *_rae1713bCtx) _rae1713bRange3() {
	__ractx._rae1713bRangeValue4()
	for __ractx.v3, __ractx.v4 = range __ractx.t11 {
		if _rae1713bRunLoop(1, func() {
			__ractx._rae1713bLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_rae1713bCtx) _rae1713bStep15() {
	__ractx.v6 = map[string]string{"frobnicate x": "unknown intercepted command: frobnicate",
		"echo a > b c": "redirect needs one target after the command", "cd /tmp": "no such directory"}
}
func (__ractx *_rae1713bCtx) _rae1713bRangeValue17() {
	__ractx.t12 = __ractx.v6
}
func (__ractx *_rae1713bCtx) _rae1713bStep19() {
	__ractx.v9 = __ractx.v1.Run(context.Background(), __ractx.v7, "")
}
func (__ractx *_rae1713bCtx) _rae1713bCond21() bool {
	return __ractx.v9.Err == nil
}
func (__ractx *_rae1713bCtx) _rae1713bStep23() {
	__ractx.v0.Errorf("%q was accepted", __ractx.v7)
}
func (__ractx *_rae1713bCtx) _rae1713bThen22() {
	__ractx._rae1713bStep23()
	panic(_rae1713bLoop{id: 2, breakLoop: false})
}
func (__ractx *_rae1713bCtx) _rae1713bIf20() {
	if __ractx._rae1713bCond21() {
		__ractx._rae1713bThen22()
	}
}
func (__ractx *_rae1713bCtx) _rae1713bCond25() bool {
	return !strings.Contains(__ractx.v9.Err.Error(), __ractx.v8)
}
func (__ractx *_rae1713bCtx) _rae1713bStep27() {
	__ractx.v0.Errorf("%q error = %v, want %q", __ractx.v7, __ractx.v9.Err, __ractx.v8)
}
func (__ractx *_rae1713bCtx) _rae1713bThen26() {
	__ractx._rae1713bStep27()
}
func (__ractx *_rae1713bCtx) _rae1713bIf24() {
	if __ractx._rae1713bCond25() {
		__ractx._rae1713bThen26()
	}
}
func (__ractx *_rae1713bCtx) _rae1713bLoop18() {
	__ractx._rae1713bStep19()
	__ractx._rae1713bIf20()
	__ractx._rae1713bIf24()
}
func (__ractx *_rae1713bCtx) _rae1713bRange16() {
	__ractx._rae1713bRangeValue17()
	for __ractx.v7, __ractx.v8 = range __ractx.t12 {
		if _rae1713bRunLoop(2, func() {
			__ractx._rae1713bLoop18()
		}) {
			return
		}
	}
}
func (__ractx *_rae1713bCtx) execute() {
	__ractx._rae1713bStep1()
	__ractx._rae1713bStep2()
	__ractx._rae1713bRange3()
	__ractx._rae1713bStep15()
	__ractx._rae1713bRange16()
}

var _rae1713bReturn = &struct{}{}
