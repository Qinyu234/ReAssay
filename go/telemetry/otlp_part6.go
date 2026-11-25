package telemetry

import "strings"

func (__ractx *_raf164bdf7Ctx) _raf164bdf7If1() {
	if __ractx._raf164bdf7Cond2() {
		__ractx._raf164bdf7Then3()
	}
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7RangeValue5() {
	__ractx.t7 = strings.Split(__ractx.v1, ",")
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Step7() {
	__ractx.v3, __ractx.v4, __ractx.v5 = strings.Cut(__ractx.v2, "=")
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Cond9() bool {
	return !__ractx.v5
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Then10() {
	panic(_raf164bdf7Loop{id: 1, breakLoop: false})
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7If8() {
	if __ractx._raf164bdf7Cond9() {
		__ractx._raf164bdf7Then10()
	}
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Step11() {
	__ractx.v3 = strings.TrimSpace(__ractx.v3)
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Step12() {
	__ractx.v4 = strings.TrimSpace(__ractx.v4)
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Cond14() bool {
	return __ractx.v3 == "" || __ractx.v4 == ""
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Then15() {
	panic(_raf164bdf7Loop{id: 1, breakLoop: false})
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7If13() {
	if __ractx._raf164bdf7Cond14() {
		__ractx._raf164bdf7Then15()
	}
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Step16() {
	__ractx.v0.Set(__ractx.v3, __ractx.v4)
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Loop6() {
	__ractx._raf164bdf7Step7()
	__ractx._raf164bdf7If8()
	__ractx._raf164bdf7Step11()
	__ractx._raf164bdf7Step12()
	__ractx._raf164bdf7If13()
	__ractx._raf164bdf7Step16()
}
func (__ractx *_raf164bdf7Ctx) _raf164bdf7Range4() {
	__ractx._raf164bdf7RangeValue5()
	for _, __ractx.v2 = range __ractx.t7 {
		if _raf164bdf7RunLoop(1, func() {
			__ractx._raf164bdf7Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_raf164bdf7Ctx) execute() {
	__ractx._raf164bdf7If1()
	__ractx._raf164bdf7Range4()
}

var _raf164bdf7Return = &struct{}{}

type _raf164bdf7Loop struct {
	id        int
	breakLoop bool
}

func _raf164bdf7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf164bdf7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf164bdf7Return {
		panic(value)
	}
}
