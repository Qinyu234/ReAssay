package commentlint

import "strings"

func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond65() bool {
	return __ractx.v20 < 0
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step67() {
	__ractx.v16 = len(__ractx.v15)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then66() {
	__ractx._ra1ab69217Step67()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If64() {
	if __ractx._ra1ab69217Cond65() {
		__ractx._ra1ab69217Then66()
		return
	} else {
		__ractx._ra1ab69217Else68()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step69() {
	__ractx.v16 = __ractx.v16 + 2 + __ractx.v20 + 1
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Else68() {
	__ractx._ra1ab69217Step69()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step70() {
	__ractx.v12 = false
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then62() {
	__ractx._ra1ab69217Step63()
	__ractx._ra1ab69217If64()
	__ractx._ra1ab69217Step70()
	panic(_ra1ab69217Loop{id: 3, breakLoop: false})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If60() {
	if __ractx._ra1ab69217Cond61() {
		__ractx._ra1ab69217Then62()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond72() bool {
	return _raAll(func() bool {
		return __ractx.v16+1 < len(__ractx.v15)
	}, func() bool {
		return __ractx.v15[__ractx.v16] == '<'
	}, func() bool {
		return __ractx.v15[__ractx.v16+1] == '#'
	})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step74() {
	__ractx.v21 = __ractx.v6 + __ractx.v16
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step75() {
	__ractx.v22 = strings.Index(__ractx.v15[__ractx.v16+2:], "#>")
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond77() bool {
	return __ractx.v22 < 0
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step79() {
	__ractx.v8 = true
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step80() {
	__ractx.v9 = __ractx.v21
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step81() {
	__ractx.v16 = len(__ractx.v15)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then78() {
	__ractx._ra1ab69217Step79()
	__ractx._ra1ab69217Step80()
	__ractx._ra1ab69217Step81()
	panic(_ra1ab69217Loop{id: 3, breakLoop: false})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If76() {
	if __ractx._ra1ab69217Cond77() {
		__ractx._ra1ab69217Then78()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step82() {
	__ractx.v23 = __ractx.v6 + __ractx.v16 + 2 + __ractx.v22 + 2
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step83() {
	__ractx.v5 = append(__ractx.v5, newFinding(__ractx.v0, __ractx.v1, __ractx.v21, __ractx.v23))
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step84() {
	__ractx.v16 = __ractx.v16 + 2 + __ractx.v22 + 2
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step85() {
	__ractx.v12 = true
}
