package shell

import "strings"

func (__ractx *_raf6789021Ctx) _raf6789021CaseBody17() {
	__ractx._raf6789021Step18()
}
func (__ractx *_raf6789021Ctx) _raf6789021Case19() bool {
	return strings.Contains(__ractx.v4, "chromium")
}
func (__ractx *_raf6789021Ctx) _raf6789021Step21() {
	__ractx.v7 = "Chromium"
}
func (__ractx *_raf6789021Ctx) _raf6789021CaseBody20() {
	__ractx._raf6789021Step21()
}
func (__ractx *_raf6789021Ctx) _raf6789021SwitchEnd22() {
}
func (__ractx *_raf6789021Ctx) _raf6789021Case23() {
	if __ractx._raf6789021Case19() {
		__ractx._raf6789021CaseBody20()
		return
	} else {
		__ractx._raf6789021SwitchEnd22()
	}
}
func (__ractx *_raf6789021Ctx) _raf6789021Case24() {
	if __ractx._raf6789021Case16() {
		__ractx._raf6789021CaseBody17()
		return
	} else {
		__ractx._raf6789021Case23()
	}
}
func (__ractx *_raf6789021Ctx) _raf6789021Case25() {
	if __ractx._raf6789021Case13() {
		__ractx._raf6789021CaseBody14()
		return
	} else {
		__ractx._raf6789021Case24()
	}
}
func (__ractx *_raf6789021Ctx) _raf6789021Switch12() {
	__ractx._raf6789021Case25()
}
func (__ractx *_raf6789021Ctx) _raf6789021Step26() {
	__ractx.v2 = append(__ractx.v2, candidate{name: __ractx.v5, label: __ractx.v7})
}
func (__ractx *_raf6789021Ctx) _raf6789021Loop6() {
	__ractx._raf6789021Step7()
	__ractx._raf6789021If8()
	__ractx._raf6789021Step11()
	__ractx._raf6789021Switch12()
	__ractx._raf6789021Step26()
	panic(_raf6789021Loop{id: 2, breakLoop: true})
}
func (__ractx *_raf6789021Ctx) _raf6789021Range4() {
	__ractx._raf6789021RangeValue5()
	for _, __ractx.v4 = range __ractx.t10 {
		if _raf6789021RunLoop(2, func() {
			__ractx._raf6789021Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_raf6789021Ctx) _raf6789021Loop3() {
	__ractx._raf6789021Range4()
}
func (__ractx *_raf6789021Ctx) _raf6789021Range1() {
	__ractx._raf6789021RangeValue2()
	for _, __ractx.v3 = range __ractx.t9 {
		if _raf6789021RunLoop(1, func() {
			__ractx._raf6789021Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_raf6789021Ctx) execute() {
	{
		__ractx.v2 = *new([]candidate)
	}
	__ractx._raf6789021Range1()
	{
		__ractx.t1 = __ractx.v2
		panic(_raf6789021Return)
	}
}

var _raf6789021Return = &struct{}{}

type _raf6789021Loop struct {
	id        int
	breakLoop bool
}
