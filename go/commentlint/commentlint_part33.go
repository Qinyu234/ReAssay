package commentlint

import "strings"

func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step42() {
	__ractx.v7++
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then40() {
	__ractx._ra1ab69217Step41()
	__ractx._ra1ab69217Step42()
	panic(_ra1ab69217Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If38() {
	if __ractx._ra1ab69217Cond39() {
		__ractx._ra1ab69217Then40()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step43() {
	__ractx.v5 = append(__ractx.v5, newFinding(__ractx.v0, __ractx.v1, __ractx.v9, __ractx.v6+__ractx.v17+2))
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step44() {
	__ractx.v8 = false
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step45() {
	__ractx.v16 = __ractx.v17 + 2
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then36() {
	__ractx._ra1ab69217Step37()
	__ractx._ra1ab69217If38()
	__ractx._ra1ab69217Step43()
	__ractx._ra1ab69217Step44()
	__ractx._ra1ab69217Step45()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If34() {
	if __ractx._ra1ab69217Cond35() {
		__ractx._ra1ab69217Then36()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond47() bool {
	return __ractx.v11 != 0
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step49() {
	__ractx.v18, __ractx.v19 = findPowerShellQuoteEnd(__ractx.v15, 0, __ractx.v11)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond51() bool {
	return !__ractx.v19
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step53() {
	__ractx.v6 = __ractx.v13 + 1
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step54() {
	__ractx.v7++
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then52() {
	__ractx._ra1ab69217Step53()
	__ractx._ra1ab69217Step54()
	panic(_ra1ab69217Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If50() {
	if __ractx._ra1ab69217Cond51() {
		__ractx._ra1ab69217Then52()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step55() {
	__ractx.v11 = 0
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step56() {
	__ractx.v16 = __ractx.v18
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then48() {
	__ractx._ra1ab69217Step49()
	__ractx._ra1ab69217If50()
	__ractx._ra1ab69217Step55()
	__ractx._ra1ab69217Step56()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If46() {
	if __ractx._ra1ab69217Cond47() {
		__ractx._ra1ab69217Then48()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond58() bool {
	return __ractx.v16 < len(__ractx.v15)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond61() bool {
	return _raAll(func() bool {
		return __ractx.v15[__ractx.v16] == '$'
	}, func() bool {
		return __ractx.v16+1 < len(__ractx.v15)
	}, func() bool {
		return __ractx.v15[__ractx.v16+1] == '{'
	})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step63() {
	__ractx.v20 = strings.IndexByte(__ractx.v15[__ractx.v16+2:], '}')
}
