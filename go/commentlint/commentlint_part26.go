package commentlint

func (__ractx *_ra25df3199Ctx) _ra25df3199Step27() {
	__ractx.v6 = __ractx.v4
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step28() {
	__ractx.v4 += 2
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Cond30() bool {
	return __ractx.v4+1 < len(__ractx.v1) && !(__ractx.v1[__ractx.v4] == '*' && __ractx.v1[__ractx.v4+1] == '/')
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step32() {
	__ractx.v4++
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Loop31() {
	__ractx._ra25df3199Step32()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199For29() {
	for __ractx._ra25df3199Cond30() {
		if _ra25df3199RunLoop(3, func() {
			__ractx._ra25df3199Loop31()
		}) {
			return
		}
	}
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Cond34() bool {
	return __ractx.v4+1 < len(__ractx.v1)
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step36() {
	__ractx.v4 += 2
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Then35() {
	__ractx._ra25df3199Step36()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199If33() {
	if __ractx._ra25df3199Cond34() {
		__ractx._ra25df3199Then35()
		return
	} else {
		__ractx._ra25df3199Else37()
	}
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step38() {
	__ractx.v4 = len(__ractx.v1)
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Else37() {
	__ractx._ra25df3199Step38()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step39() {
	__ractx.v3 = append(__ractx.v3, newFinding(__ractx.v0, __ractx.v1, __ractx.v6, __ractx.v4))
}
func (__ractx *_ra25df3199Ctx) _ra25df3199CaseBody26() {
	__ractx._ra25df3199Step27()
	__ractx._ra25df3199Step28()
	__ractx._ra25df3199For29()
	__ractx._ra25df3199If33()
	__ractx._ra25df3199Step39()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step41() {
	__ractx.v4++
}
func (__ractx *_ra25df3199Ctx) _ra25df3199SwitchDefault40() {
	__ractx._ra25df3199Step41()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Case42() {
	if __ractx._ra25df3199Case25() {
		__ractx._ra25df3199CaseBody26()
		return
	} else {
		__ractx._ra25df3199SwitchDefault40()
	}
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Case43() {
	if __ractx._ra25df3199Case16() {
		__ractx._ra25df3199CaseBody17()
		return
	} else {
		__ractx._ra25df3199Case42()
	}
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Case44() {
	if __ractx._ra25df3199Case13() {
		__ractx._ra25df3199CaseBody14()
		return
	} else {
		__ractx._ra25df3199Case43()
	}
}
