package commentlint

import "strings"

func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then73() {
	__ractx._ra1ab69217Step74()
	__ractx._ra1ab69217Step75()
	__ractx._ra1ab69217If76()
	__ractx._ra1ab69217Step82()
	__ractx._ra1ab69217Step83()
	__ractx._ra1ab69217Step84()
	__ractx._ra1ab69217Step85()
	panic(_ra1ab69217Loop{id: 3, breakLoop: false})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If71() {
	if __ractx._ra1ab69217Cond72() {
		__ractx._ra1ab69217Then73()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Case87() bool {
	return _ra1ab69217Any(func() bool {
		return __ractx.t27 == '\''
	}, func() bool {
		return __ractx.t27 == '"'
	})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step89() {
	__ractx.v24, __ractx.v25 = findPowerShellQuoteEnd(__ractx.v15, __ractx.v16+1, __ractx.v15[__ractx.v16])
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond91() bool {
	return !__ractx.v25 && __ractx.v2
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step93() {
	__ractx.v11 = __ractx.v15[__ractx.v16]
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step94() {
	__ractx.v16 = len(__ractx.v15)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then92() {
	__ractx._ra1ab69217Step93()
	__ractx._ra1ab69217Step94()
	panic(_ra1ab69217Loop{id: 3, breakLoop: false})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If90() {
	if __ractx._ra1ab69217Cond91() {
		__ractx._ra1ab69217Then92()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step95() {
	__ractx.v16 = __ractx.v24
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step96() {
	__ractx.v12 = true
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217CaseBody88() {
	__ractx._ra1ab69217Step89()
	__ractx._ra1ab69217If90()
	__ractx._ra1ab69217Step95()
	__ractx._ra1ab69217Step96()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Case97() bool {
	return __ractx.t27 == '@'
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond100() bool {
	return _raAll(func() bool {
		return __ractx.v16+1 < len(__ractx.v15)
	}, func() bool {
		return (__ractx.v15[__ractx.v16+
			1] == '\'' || __ractx.v15[__ractx.v16+1] == '"')
	}, func() bool {
		return strings.TrimSpace(__ractx.v15[__ractx.v16+2:]) == ""
	})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step102() {
	__ractx.v10 = string(__ractx.v15[__ractx.v16+1]) + "@"
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step103() {
	__ractx.v16 = len(__ractx.v15)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then101() {
	__ractx._ra1ab69217Step102()
	__ractx._ra1ab69217Step103()
	panic(_ra1ab69217Loop{id: 3, breakLoop: false})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If99() {
	if __ractx._ra1ab69217Cond100() {
		__ractx._ra1ab69217Then101()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step104() {
	__ractx.v12 = false
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step105() {
	__ractx.v16++
}
