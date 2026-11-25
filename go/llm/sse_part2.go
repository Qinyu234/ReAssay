package llm

import "strings"

func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcIf14() {
	if __ractx._ra2fd3e2dcCond15() {
		__ractx._ra2fd3e2dcThen16()
	}
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcStep17() {
	__ractx.v9, __ractx.v10, _ = strings.Cut(__ractx.v7, ":")
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcStep18() {
	__ractx.v10 = strings.TrimPrefix(__ractx.v10, " ")
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCase20() bool {
	return __ractx.t13 == "event"
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcStep22() {
	__ractx.v4 = __ractx.v10
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCaseBody21() {
	__ractx._ra2fd3e2dcStep22()
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCase23() bool {
	return __ractx.t13 == "data"
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcStep25() {
	__ractx.v5 = append(__ractx.v5, __ractx.v10)
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCaseBody24() {
	__ractx._ra2fd3e2dcStep25()
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcSwitchEnd26() {
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCase27() {
	if __ractx._ra2fd3e2dcCase23() {
		__ractx._ra2fd3e2dcCaseBody24()
		return
	} else {
		__ractx._ra2fd3e2dcSwitchEnd26()
	}
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCase28() {
	if __ractx._ra2fd3e2dcCase20() {
		__ractx._ra2fd3e2dcCaseBody21()
		return
	} else {
		__ractx._ra2fd3e2dcCase27()
	}
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcSwitch19() {
	__ractx.t13 = __ractx.v9
	__ractx._ra2fd3e2dcCase28()
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcLoop5() {
	__ractx._ra2fd3e2dcStep6()
	__ractx._ra2fd3e2dcIf7()
	__ractx._ra2fd3e2dcIf14()
	__ractx._ra2fd3e2dcStep17()
	__ractx._ra2fd3e2dcStep18()
	__ractx._ra2fd3e2dcSwitch19()
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcFor3() {
	for __ractx._ra2fd3e2dcCond4() {
		if _ra2fd3e2dcRunLoop(1, func() {
			__ractx._ra2fd3e2dcLoop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcCond30() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcIfInit31() {
	__ractx.v11 = __ractx.v3.Err()
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcThen32() {
	{
		__ractx.t2 = __ractx.v11
		panic(_ra2fd3e2dcReturn)
	}
}
func (__ractx *_ra2fd3e2dcCtx) _ra2fd3e2dcIf29() {
	__ractx._ra2fd3e2dcIfInit31()
	if __ractx._ra2fd3e2dcCond30() {
		__ractx._ra2fd3e2dcThen32()
	}
}
