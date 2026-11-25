package localtoken_test

import (
	"net/http/httptest"
	"reassay/localtoken"
)

func (__ractx *_rab822aa3dCtx) _rab822aa3dStep2() {
	__ractx.v2 = []struct {
		header string
		want   bool
	}{{"Bearer abc123", true}, {"Bearer  abc123 ", true},
		{"Bearer abc124", false}, {"Bearer ", false}, {"abc123", false}, {"bearer abc123", false}, {"", false}}
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dRangeValue4() {
	__ractx.t7 = __ractx.v2
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dStep6() {
	__ractx.v4 = httptest.NewRequest("GET", "/", nil)
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dCond8() bool {
	return __ractx.v3.header != ""
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dStep10() {
	__ractx.v4.Header.Set("Authorization", __ractx.v3.header)
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dThen9() {
	__ractx._rab822aa3dStep10()
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dIf7() {
	if __ractx._rab822aa3dCond8() {
		__ractx._rab822aa3dThen9()
	}
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dCond12() bool {
	return __ractx.v5 != __ractx.v3.want
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dIfInit13() {
	__ractx.v5 = localtoken.Check(__ractx.v4, __ractx.v1)
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dStep15() {
	__ractx.v0.Fatalf("Check(%q) = %v, want %v", __ractx.v3.header, __ractx.v5, __ractx.v3.want)
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dThen14() {
	__ractx._rab822aa3dStep15()
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dIf11() {
	__ractx._rab822aa3dIfInit13()
	if __ractx._rab822aa3dCond12() {
		__ractx._rab822aa3dThen14()
	}
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dLoop5() {
	__ractx._rab822aa3dStep6()
	__ractx._rab822aa3dIf7()
	__ractx._rab822aa3dIf11()
}
func (__ractx *_rab822aa3dCtx) _rab822aa3dRange3() {
	__ractx._rab822aa3dRangeValue4()
	for _, __ractx.v3 = range __ractx.t7 {
		if _rab822aa3dRunLoop(1, func() {
			__ractx._rab822aa3dLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_rab822aa3dCtx) execute() {
	__ractx._rab822aa3dStep1()
	__ractx._rab822aa3dStep2()
	__ractx._rab822aa3dRange3()
}

var _rab822aa3dReturn = &struct{}{}

type _rab822aa3dLoop struct {
	id        int
	breakLoop bool
}

func _rab822aa3dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
