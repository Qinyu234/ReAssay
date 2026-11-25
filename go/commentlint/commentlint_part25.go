package commentlint

type _ra25df3199Ctx struct {
	v0     string
	v1     []byte
	t2     []Finding
	v3     []Finding
	v4     int
	v5     int
	v6     int
	defers []func()
}

func (__ractx *_ra25df3199Ctx) _ra25df3199Step1() {
	__ractx.v3 = make([]Finding, 0)
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Init3() {
	__ractx.v4 = 0
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Cond4() bool {
	return __ractx.v4 < len(__ractx.v1)
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Case7() bool {
	return _raAll(func() bool {
		return __ractx.v1[__ractx.v4] == '"'
	}, func() bool {
		return __ractx.v4 > 0
	}, func() bool {
		return __ractx.v1[__ractx.v4-1] == '@'
	})
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step9() {
	__ractx.v4 = skipVerbatim(__ractx.v1, __ractx.v4)
}
func (__ractx *_ra25df3199Ctx) _ra25df3199CaseBody8() {
	__ractx._ra25df3199Step9()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Case10() bool {
	return __ractx.v1[__ractx.v4] == '\''
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step12() {
	__ractx.v4 = skipQuoted(__ractx.v1, __ractx.v4, '\'')
}
func (__ractx *_ra25df3199Ctx) _ra25df3199CaseBody11() {
	__ractx._ra25df3199Step12()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Case13() bool {
	return __ractx.v1[__ractx.v4] == '"'
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step15() {
	__ractx.v4 = skipQuoted(__ractx.v1, __ractx.v4, '"')
}
func (__ractx *_ra25df3199Ctx) _ra25df3199CaseBody14() {
	__ractx._ra25df3199Step15()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Case16() bool {
	return _raAll(func() bool {
		return __ractx.v1[__ractx.v4] == '/'
	}, func() bool {
		return __ractx.v4+1 < len(__ractx.v1)
	}, func() bool {
		return __ractx.v1[__ractx.v4+1] == '/'
	})
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step18() {
	__ractx.v5 = __ractx.v4
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step19() {
	__ractx.v4 += 2
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Cond21() bool {
	return __ractx.v4 < len(__ractx.v1) && __ractx.v1[__ractx.v4] != '\n'
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step23() {
	__ractx.v4++
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Loop22() {
	__ractx._ra25df3199Step23()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199For20() {
	for __ractx._ra25df3199Cond21() {
		if _ra25df3199RunLoop(2, func() {
			__ractx._ra25df3199Loop22()
		}) {
			return
		}
	}
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Step24() {
	__ractx.v3 = append(__ractx.v3, newFinding(__ractx.v0, __ractx.v1, __ractx.v5, __ractx.v4))
}
func (__ractx *_ra25df3199Ctx) _ra25df3199CaseBody17() {
	__ractx._ra25df3199Step18()
	__ractx._ra25df3199Step19()
	__ractx._ra25df3199For20()
	__ractx._ra25df3199Step24()
}
func (__ractx *_ra25df3199Ctx) _ra25df3199Case25() bool {
	return _raAll(func() bool {
		return __ractx.v1[__ractx.v4] == '/'
	}, func() bool {
		return __ractx.v4+1 < len(__ractx.v1)
	}, func() bool {
		return __ractx.v1[__ractx.v4+1] == '*'
	})
}
