package cases

import "strings"

func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Range9() {
	__ractx._raa0e96fe2RangeValue10()
	for _, __ractx.v7 = range __ractx.t12 {
		if _raa0e96fe2RunLoop(2, func() {
			__ractx._raa0e96fe2Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Cond21() bool {
	return !__ractx.v6
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Then22() {
	panic(_raa0e96fe2Loop{id: 1, breakLoop: false})
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2If20() {
	if __ractx._raa0e96fe2Cond21() {
		__ractx._raa0e96fe2Then22()
	}
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Cond24() bool {
	return __ractx.v9 != ""
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2IfInit25() {
	__ractx.v9 = raceToolchainMissing(__ractx.v5)
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Step27() {
	__ractx.v4 = append(__ractx.v4, __ractx.v9)
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Then26() {
	__ractx._raa0e96fe2Step27()
	panic(_raa0e96fe2Loop{id: 1, breakLoop: false})
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2If23() {
	__ractx._raa0e96fe2IfInit25()
	if __ractx._raa0e96fe2Cond24() {
		__ractx._raa0e96fe2Then26()
	}
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Loop3() {
	__ractx._raa0e96fe2If4()
	__ractx._raa0e96fe2Step8()
	__ractx._raa0e96fe2Range9()
	__ractx._raa0e96fe2If20()
	__ractx._raa0e96fe2If23()
	{
		__ractx.t2, __ractx.t3 = __ractx.v5, ""
		panic(_raa0e96fe2Return)
	}
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Range1() {
	__ractx._raa0e96fe2RangeValue2()
	for _, __ractx.v5 = range __ractx.t11 {
		if _raa0e96fe2RunLoop(1, func() {
			__ractx._raa0e96fe2Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Cond29() bool {
	return len(__ractx.v4) == 0
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2Then30() {
	{
		__ractx.t2, __ractx.t3 = Variant{}, "no runtime variants"
		panic(_raa0e96fe2Return)
	}
}
func (__ractx *_raa0e96fe2Ctx) _raa0e96fe2If28() {
	if __ractx._raa0e96fe2Cond29() {
		__ractx._raa0e96fe2Then30()
	}
}
func (__ractx *_raa0e96fe2Ctx) execute() {
	{
		__ractx.v4 = *new([]string)
	}
	__ractx._raa0e96fe2Range1()
	__ractx._raa0e96fe2If28()
	{
		__ractx.t2, __ractx.t3 = Variant{}, strings.Join(__ractx.v4, "; ")
		panic(_raa0e96fe2Return)
	}
}

var _raa0e96fe2Return = &struct{}{}

type _raa0e96fe2Loop struct {
	id        int
	breakLoop bool
}
