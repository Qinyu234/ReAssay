package commentlint

func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Cond19() bool {
	return string(__ractx.v1[__ractx.v4:__ractx.v4+3]) == __ractx.v5
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step21() {
	__ractx.v4 += 3
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Then20() {
	__ractx._ra6e5d2142Step21()
	panic(_ra6e5d2142Loop{id: 2, breakLoop: true})
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142If18() {
	if __ractx._ra6e5d2142Cond19() {
		__ractx._ra6e5d2142Then20()
	}
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step22() {
	__ractx.v4++
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Loop13() {
	__ractx._ra6e5d2142If14()
	__ractx._ra6e5d2142If18()
	__ractx._ra6e5d2142Step22()
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142For11() {
	for __ractx._ra6e5d2142Cond12() {
		if _ra6e5d2142RunLoop(2, func() {
			__ractx._ra6e5d2142Loop13()
		}) {
			return
		}
	}
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Then8() {
	__ractx._ra6e5d2142Step9()
	__ractx._ra6e5d2142Step10()
	__ractx._ra6e5d2142For11()
	panic(_ra6e5d2142Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142If6() {
	if __ractx._ra6e5d2142Cond7() {
		__ractx._ra6e5d2142Then8()
	}
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Case24() bool {
	return _ra6e5d2142Any(func() bool {
		return __ractx.t8 == '\''
	}, func() bool {
		return __ractx.t8 == '"'
	})
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step26() {
	__ractx.v4 = skipQuoted(__ractx.v1, __ractx.v4, __ractx.v1[__ractx.v4])
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142CaseBody25() {
	__ractx._ra6e5d2142Step26()
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Case27() bool {
	return __ractx.t8 == '#'
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step29() {
	__ractx.v6 = __ractx.v4
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Cond31() bool {
	return __ractx.v4 < len(__ractx.v1) && __ractx.v1[__ractx.v4] != '\n'
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step33() {
	__ractx.v4++
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Loop32() {
	__ractx._ra6e5d2142Step33()
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142For30() {
	for __ractx._ra6e5d2142Cond31() {
		if _ra6e5d2142RunLoop(3, func() {
			__ractx._ra6e5d2142Loop32()
		}) {
			return
		}
	}
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step34() {
	__ractx.v3 = append(__ractx.v3, newFinding(__ractx.v0, __ractx.v1, __ractx.v6, __ractx.v4))
}
