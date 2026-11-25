package bash

func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Step13() {
	__ractx.v2.WriteByte('\n')
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1CaseBody12() {
	__ractx._raf2b2eae1Step13()
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Case14() bool {
	return __ractx.t5 == 't'
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Step16() {
	__ractx.v2.WriteByte('\t')
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1CaseBody15() {
	__ractx._raf2b2eae1Step16()
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Case17() bool {
	return __ractx.t5 == '\\'
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Step19() {
	__ractx.v2.WriteByte('\\')
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1CaseBody18() {
	__ractx._raf2b2eae1Step19()
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Step21() {
	__ractx.v2.WriteByte('\\')
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Step22() {
	__ractx.v2.WriteByte(__ractx.v0[__ractx.v3])
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1SwitchDefault20() {
	__ractx._raf2b2eae1Step21()
	__ractx._raf2b2eae1Step22()
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Case23() {
	if __ractx._raf2b2eae1Case17() {
		__ractx._raf2b2eae1CaseBody18()
		return
	} else {
		__ractx._raf2b2eae1SwitchDefault20()
	}
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Case24() {
	if __ractx._raf2b2eae1Case14() {
		__ractx._raf2b2eae1CaseBody15()
		return
	} else {
		__ractx._raf2b2eae1Case23()
	}
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Case25() {
	if __ractx._raf2b2eae1Case11() {
		__ractx._raf2b2eae1CaseBody12()
		return
	} else {
		__ractx._raf2b2eae1Case24()
	}
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Switch10() {
	__ractx.t5 = __ractx.v0[__ractx.v3]
	__ractx._raf2b2eae1Case25()
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Loop4() {
	__ractx._raf2b2eae1If5()
	__ractx._raf2b2eae1Step9()
	__ractx._raf2b2eae1Switch10()
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1Post26() {
	__ractx.v3++
}
func (__ractx *_raf2b2eae1Ctx) _raf2b2eae1For1() {
	__ractx._raf2b2eae1Init2()
	for __ractx._raf2b2eae1Cond3() {
		if _raf2b2eae1RunLoop(1, func() {
			__ractx._raf2b2eae1Loop4()
		}) {
			return
		}
		__ractx._raf2b2eae1Post26()
	}
}
