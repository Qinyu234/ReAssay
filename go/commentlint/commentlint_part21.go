package commentlint

func (__ractx *_rafe7688eeCtx) _rafe7688eeFor17() {
	for __ractx._rafe7688eeCond18() {
		if _rafe7688eeRunLoop(2, func() {
			__ractx._rafe7688eeLoop19()
		}) {
			return
		}
	}
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCond22() bool {
	return __ractx.v4+1 < len(__ractx.v1)
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeStep24() {
	__ractx.v4 += 2
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeThen23() {
	__ractx._rafe7688eeStep24()
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeIf21() {
	if __ractx._rafe7688eeCond22() {
		__ractx._rafe7688eeThen23()
		return
	} else {
		__ractx._rafe7688eeElse25()
	}
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeStep26() {
	__ractx.v4 = len(__ractx.v1)
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeElse25() {
	__ractx._rafe7688eeStep26()
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeStep27() {
	__ractx.v3 = append(__ractx.v3, newFinding(__ractx.v0, __ractx.v1, __ractx.v5, __ractx.v4))
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCaseBody14() {
	__ractx._rafe7688eeStep15()
	__ractx._rafe7688eeStep16()
	__ractx._rafe7688eeFor17()
	__ractx._rafe7688eeIf21()
	__ractx._rafe7688eeStep27()
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeStep29() {
	__ractx.v4++
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeSwitchDefault28() {
	__ractx._rafe7688eeStep29()
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCase30() {
	if __ractx._rafe7688eeCase13() {
		__ractx._rafe7688eeCaseBody14()
		return
	} else {
		__ractx._rafe7688eeSwitchDefault28()
	}
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCase31() {
	if __ractx._rafe7688eeCase10() {
		__ractx._rafe7688eeCaseBody11()
		return
	} else {
		__ractx._rafe7688eeCase30()
	}
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeCase32() {
	if __ractx._rafe7688eeCase7() {
		__ractx._rafe7688eeCaseBody8()
		return
	} else {
		__ractx._rafe7688eeCase31()
	}
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeSwitch6() {
	__ractx._rafe7688eeCase32()
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeLoop5() {
	__ractx._rafe7688eeSwitch6()
}
func (__ractx *_rafe7688eeCtx) _rafe7688eeFor2() {
	__ractx._rafe7688eeInit3()
	for __ractx._rafe7688eeCond4() {
		if _rafe7688eeRunLoop(1, func() {
			__ractx._rafe7688eeLoop5()
		}) {
			return
		}
	}
}
