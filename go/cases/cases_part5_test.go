package cases

import (
	"strings"
	"testing"
)

type _raf4cee081Ctx struct {
	v0     *testing.T
	v1     []string
	v2     map[string]string
	v3     string
	v4     string
	v5     string
	v6     bool
	v7     string
	v8     bool
	v9     string
	v10    string
	defers []func()
	t12    []string
	t13    map[string]string
}

func (__ractx *_raf4cee081Ctx) _raf4cee081Step1() {
	__ractx.v0.Setenv("GOPROXY", "https://example.invalid")
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Step2() {
	__ractx.v1 = commandEnv(Command{Env: map[string]string{"CASE_VALUE": "fixed"}}, __ractx.v0.TempDir())
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Step3() {
	__ractx.v2 = make(map[string]string)
}
func (__ractx *_raf4cee081Ctx) _raf4cee081RangeValue5() {
	__ractx.t12 = __ractx.v1
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Step7() {
	__ractx.v4, __ractx.v5, __ractx.v6 = strings.Cut(__ractx.v3, "=")
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Cond9() bool {
	return !__ractx.v6
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Step11() {
	__ractx.v0.Fatalf("invalid environment entry %q", __ractx.v3)
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Then10() {
	__ractx._raf4cee081Step11()
}
func (__ractx *_raf4cee081Ctx) _raf4cee081If8() {
	if __ractx._raf4cee081Cond9() {
		__ractx._raf4cee081Then10()
	}
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Step12() {
	__ractx.v7 = strings.ToUpper(__ractx.v4)
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Cond14() bool {
	return __ractx.v8
}
func (__ractx *_raf4cee081Ctx) _raf4cee081IfInit15() {
	_, __ractx.v8 = __ractx.v2[__ractx.v7]
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Step17() {
	__ractx.v0.Fatalf("duplicate environment key %q", __ractx.v4)
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Then16() {
	__ractx._raf4cee081Step17()
}
func (__ractx *_raf4cee081Ctx) _raf4cee081If13() {
	__ractx._raf4cee081IfInit15()
	if __ractx._raf4cee081Cond14() {
		__ractx._raf4cee081Then16()
	}
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Step18() {
	__ractx.v2[__ractx.v7] = __ractx.v5
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Loop6() {
	__ractx._raf4cee081Step7()
	__ractx._raf4cee081If8()
	__ractx._raf4cee081Step12()
	__ractx._raf4cee081If13()
	__ractx._raf4cee081Step18()
}
func (__ractx *_raf4cee081Ctx) _raf4cee081Range4() {
	__ractx._raf4cee081RangeValue5()
	for _, __ractx.v3 = range __ractx.t12 {
		if _raf4cee081RunLoop(1, func() {
			__ractx._raf4cee081Loop6()
		}) {
			return
		}
	}
}
