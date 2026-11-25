package commentlint

import "unicode"

func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step7() {
	__ractx.v6 = __ractx.v5
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Cond9() bool {
	return __ractx.v6 < len(__ractx.v1) && __ractx.v1[__ractx.v6] != '\n'
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step11() {
	__ractx.v6++
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Loop10() {
	__ractx._rab2a2a417Step11()
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417For8() {
	for __ractx._rab2a2a417Cond9() {
		if _rab2a2a417RunLoop(2, func() {
			__ractx._rab2a2a417Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step12() {
	__ractx.v7 = __ractx.v6
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Cond14() bool {
	return __ractx.v7 > __ractx.v5 && __ractx.v1[__ractx.v7-1] == '\r'
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step16() {
	__ractx.v7--
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Then15() {
	__ractx._rab2a2a417Step16()
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417If13() {
	if __ractx._rab2a2a417Cond14() {
		__ractx._rab2a2a417Then15()
	}
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step17() {
	__ractx.v8 = string(__ractx.v1[__ractx.v5:__ractx.v7])
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step18() {
	__ractx.v9 = 1
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417RangeValue20() {
	__ractx.t12 = __ractx.v8
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Cond23() bool {
	return unicode.Is(unicode.Han, __ractx.v10)
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step25() {
	__ractx.v3 = append(__ractx.v3, Finding{Path: __ractx.v0,
		Line: __ractx.v4, Column: __ractx.v9, Text: cleanText(__ractx.v8)})
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Then24() {
	__ractx._rab2a2a417Step25()
	panic(_rab2a2a417Loop{id: 3, breakLoop: true})
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417If22() {
	if __ractx._rab2a2a417Cond23() {
		__ractx._rab2a2a417Then24()
	}
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Step26() {
	__ractx.v9++
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Loop21() {
	__ractx._rab2a2a417If22()
	__ractx._rab2a2a417Step26()
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Range19() {
	__ractx._rab2a2a417RangeValue20()
	for _, __ractx.v10 = range __ractx.t12 {
		if _rab2a2a417RunLoop(3, func() {
			__ractx._rab2a2a417Loop21()
		}) {
			return
		}
	}
}
func (__ractx *_rab2a2a417Ctx) _rab2a2a417Cond28() bool {
	return __ractx.v6 >= len(__ractx.v1)
}
