package commentlint

func (__ractx *_raa4954ac7Ctx) _raa4954ac7Cond3() bool {
	return __ractx.v1 > len(__ractx.v0)
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Step5() {
	__ractx.v1 = len(__ractx.v0)
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Then4() {
	__ractx._raa4954ac7Step5()
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7If2() {
	if __ractx._raa4954ac7Cond3() {
		__ractx._raa4954ac7Then4()
	}
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Init7() {
	__ractx.v6 = 0
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Cond8() bool {
	return __ractx.v6 < __ractx.v1
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Cond11() bool {
	return __ractx.v0[__ractx.v6] == '\n'
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Step13() {
	__ractx.v4++
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Step14() {
	__ractx.v5 = 1
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Then12() {
	__ractx._raa4954ac7Step13()
	__ractx._raa4954ac7Step14()
	panic(_raa4954ac7Loop{id: 1, breakLoop: false})
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7If10() {
	if __ractx._raa4954ac7Cond11() {
		__ractx._raa4954ac7Then12()
	}
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Step15() {
	__ractx.v5++
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Loop9() {
	__ractx._raa4954ac7If10()
	__ractx._raa4954ac7Step15()
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7Post16() {
	__ractx.v6++
}
func (__ractx *_raa4954ac7Ctx) _raa4954ac7For6() {
	__ractx._raa4954ac7Init7()
	for __ractx._raa4954ac7Cond8() {
		if _raa4954ac7RunLoop(1, func() {
			__ractx._raa4954ac7Loop9()
		}) {
			return
		}
		__ractx._raa4954ac7Post16()
	}
}
func (__ractx *_raa4954ac7Ctx) execute() {
	__ractx._raa4954ac7Step1()
	__ractx._raa4954ac7If2()
	__ractx._raa4954ac7For6()
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, __ractx.v5
		panic(_raa4954ac7Return)
	}
}

var _raa4954ac7Return = &struct{}{}

type _raa4954ac7Loop struct {
	id        int
	breakLoop bool
}

func _raa4954ac7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa4954ac7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa4954ac7Return {
		panic(value)
	}
}
