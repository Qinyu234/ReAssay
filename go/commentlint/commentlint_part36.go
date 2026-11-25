package commentlint

func (__ractx *_ra1ab69217Ctx) _ra1ab69217CaseBody98() {
	__ractx._ra1ab69217If99()
	__ractx._ra1ab69217Step104()
	__ractx._ra1ab69217Step105()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Case106() bool {
	return __ractx.t27 == '#'
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Cond109() bool {
	return __ractx.v12
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step111() {
	__ractx.v5 = append(__ractx.v5, newFinding(__ractx.v0, __ractx.v1, __ractx.v6+__ractx.v16, __ractx.v14))
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step112() {
	__ractx.v16 = len(__ractx.v15)
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Then110() {
	__ractx._ra1ab69217Step111()
	__ractx._ra1ab69217Step112()
	panic(_ra1ab69217Loop{id: 3, breakLoop: false})
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217If108() {
	if __ractx._ra1ab69217Cond109() {
		__ractx._ra1ab69217Then110()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step113() {
	__ractx.v12 = false
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step114() {
	__ractx.v16++
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217CaseBody107() {
	__ractx._ra1ab69217If108()
	__ractx._ra1ab69217Step113()
	__ractx._ra1ab69217Step114()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step116() {
	__ractx.v12 = endsPowerShellToken(__ractx.v15[__ractx.v16])
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Step117() {
	__ractx.v16++
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217SwitchDefault115() {
	__ractx._ra1ab69217Step116()
	__ractx._ra1ab69217Step117()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Case118() {
	if __ractx._ra1ab69217Case106() {
		__ractx._ra1ab69217CaseBody107()
		return
	} else {
		__ractx._ra1ab69217SwitchDefault115()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Case119() {
	if __ractx._ra1ab69217Case97() {
		__ractx._ra1ab69217CaseBody98()
		return
	} else {
		__ractx._ra1ab69217Case118()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Case120() {
	if __ractx._ra1ab69217Case87() {
		__ractx._ra1ab69217CaseBody88()
		return
	} else {
		__ractx._ra1ab69217Case119()
	}
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Switch86() {
	__ractx.t27 = __ractx.v15[__ractx.v16]
	__ractx._ra1ab69217Case120()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217Loop59() {
	__ractx._ra1ab69217If60()
	__ractx._ra1ab69217If71()
	__ractx._ra1ab69217Switch86()
}
func (__ractx *_ra1ab69217Ctx) _ra1ab69217For57() {
	for __ractx._ra1ab69217Cond58() {
		if _ra1ab69217RunLoop(3, func() {
			__ractx._ra1ab69217Loop59()
		}) {
			return
		}
	}
}
