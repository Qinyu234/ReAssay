package commentlint

import "strings"

func (__ractx *_ra1ab69217Ctx) _ra1ab69217For12() {
	for __ractx._ra1ab69217Cond13() {
		if _ra1ab69217RunLoop(2, func() {
			__ractx._ra1ab69217Loop14()
		}) {
			return
		}
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step16() {
	__ractx.v14 = __ractx.v13
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond18() bool {
	return __ractx.v14 > __ractx.v6 && __ractx.v1[__ractx.v14-1] == '\r'
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step20() {
	__ractx.v14--
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then19() {
	__ractx._ra1ab69217Step20()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If17() {
	if __ractx._ra1ab69217Cond18() {
		__ractx._ra1ab69217Then19()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step21() {
	__ractx.v15 = string(__ractx.v1[__ractx.v6:__ractx.v14])
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step22() {
	__ractx.v12 = true
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step23() {
	__ractx.v16 = 0
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond25() bool {
	return __ractx.v10 != ""
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond28() bool {
	return !strings.HasPrefix(__ractx.v15, __ractx.v10)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step30() {
	__ractx.v6 = __ractx.v13 + 1
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step31() {
	__ractx.v7++
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then29() {
	__ractx._ra1ab69217Step30()
	__ractx._ra1ab69217Step31()
	panic(_ra1ab69217Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If27() {
	if __ractx._ra1ab69217Cond28() {
		__ractx._ra1ab69217Then29()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step32() {
	__ractx.v16 = len(__ractx.v10)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step33() {
	__ractx.v10 = ""
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then26() {
	__ractx._ra1ab69217If27()
	__ractx._ra1ab69217Step32()
	__ractx._ra1ab69217Step33()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If24() {
	if __ractx._ra1ab69217Cond25() {
		__ractx._ra1ab69217Then26()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond35() bool {
	return __ractx.v8
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step37() {
	__ractx.v17 = strings.Index(__ractx.v15, "#>")
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond39() bool {
	return __ractx.v17 < 0
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step41() {
	__ractx.v6 = __ractx.v13 + 1
}
