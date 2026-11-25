package bash

import "strings"

func (__ractx *_ra359fea94Ctx) _ra359fea94Step15() {
	__ractx.v5 = "/"
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Then14() {
	__ractx._ra359fea94Step15()
}
func (__ractx *_ra359fea94Ctx) _ra359fea94If12() {
	if __ractx._ra359fea94Cond13() {
		__ractx._ra359fea94Then14()
	}
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Step16() {
	__ractx.v4 = __ractx.v5 + "/" + __ractx.v4
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Then10() {
	__ractx._ra359fea94Step11()
	__ractx._ra359fea94If12()
	__ractx._ra359fea94Step16()
}
func (__ractx *_ra359fea94Ctx) _ra359fea94If8() {
	if __ractx._ra359fea94Cond9() {
		__ractx._ra359fea94Then10()
	}
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Step17() {
	__ractx.v6 = make([]string, 0, strings.Count(__ractx.v4, "/")+1)
}
func (__ractx *_ra359fea94Ctx) _ra359fea94RangeValue19() {
	__ractx.t9 = strings.Split(__ractx.v4, "/")
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Case22() bool {
	return _ra359fea94Any(func() bool {
		return __ractx.t10 == ""
	}, func() bool {
		return __ractx.t10 == "."
	})
}
func (__ractx *_ra359fea94Ctx) _ra359fea94CaseBody23() {
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Case24() bool {
	return __ractx.t10 == ".."
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Cond27() bool {
	return len(__ractx.v6) > 0
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Step29() {
	__ractx.v6 = __ractx.v6[:len(__ractx.v6)-1]
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Then28() {
	__ractx._ra359fea94Step29()
}
func (__ractx *_ra359fea94Ctx) _ra359fea94If26() {
	if __ractx._ra359fea94Cond27() {
		__ractx._ra359fea94Then28()
	}
}
func (__ractx *_ra359fea94Ctx) _ra359fea94CaseBody25() {
	__ractx._ra359fea94If26()
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Step31() {
	__ractx.v6 = append(__ractx.v6, __ractx.v7)
}
func (__ractx *_ra359fea94Ctx) _ra359fea94SwitchDefault30() {
	__ractx._ra359fea94Step31()
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Case32() {
	if __ractx._ra359fea94Case24() {
		__ractx._ra359fea94CaseBody25()
		return
	} else {
		__ractx._ra359fea94SwitchDefault30()
	}
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Case33() {
	if __ractx._ra359fea94Case22() {
		__ractx._ra359fea94CaseBody23()
		return
	} else {
		__ractx._ra359fea94Case32()
	}
}
func (__ractx *_ra359fea94Ctx) _ra359fea94Switch21() {
	__ractx.t10 = __ractx.v7
	__ractx._ra359fea94Case33()
}
