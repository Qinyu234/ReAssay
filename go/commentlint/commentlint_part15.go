package commentlint

func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step16() {
	__ractx.v4 += 2
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Cond18() bool {
	return __ractx.v4 < len(__ractx.v1) && __ractx.v1[__ractx.v4] != '\n'
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step20() {
	__ractx.v4++
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Loop19() {
	__ractx._ra386e0d85Step20()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85For17() {
	for __ractx._ra386e0d85Cond18() {
		if _ra386e0d85RunLoop(2, func() {
			__ractx._ra386e0d85Loop19()
		}) {
			return
		}
	}
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step21() {
	__ractx.v3 = append(__ractx.v3, newFinding(__ractx.v0, __ractx.v1, __ractx.v5, __ractx.v4))
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85CaseBody14() {
	__ractx._ra386e0d85Step15()
	__ractx._ra386e0d85Step16()
	__ractx._ra386e0d85For17()
	__ractx._ra386e0d85Step21()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Case22() bool {
	return _raAll(func() bool {
		return __ractx.v1[__ractx.v4] == '/'
	}, func() bool {
		return __ractx.v4+1 < len(__ractx.v1)
	}, func() bool {
		return __ractx.v1[__ractx.v4+1] == '*'
	})
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step24() {
	__ractx.v6 = __ractx.v4
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step25() {
	__ractx.v4 += 2
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Cond27() bool {
	return __ractx.v4+1 < len(__ractx.v1) && !(__ractx.v1[__ractx.v4] == '*' && __ractx.v1[__ractx.v4+1] == '/')
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step29() {
	__ractx.v4++
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Loop28() {
	__ractx._ra386e0d85Step29()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85For26() {
	for __ractx._ra386e0d85Cond27() {
		if _ra386e0d85RunLoop(3, func() {
			__ractx._ra386e0d85Loop28()
		}) {
			return
		}
	}
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Cond31() bool {
	return __ractx.v4+1 < len(__ractx.v1)
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step33() {
	__ractx.v4 += 2
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Then32() {
	__ractx._ra386e0d85Step33()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85If30() {
	if __ractx._ra386e0d85Cond31() {
		__ractx._ra386e0d85Then32()
		return
	} else {
		__ractx._ra386e0d85Else34()
	}
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step35() {
	__ractx.v4 = len(__ractx.v1)
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Else34() {
	__ractx._ra386e0d85Step35()
}
func (__ractx *_ra386e0d85Ctx) _ra386e0d85Step36() {
	__ractx.v3 = append(__ractx.v3, newFinding(__ractx.v0, __ractx.v1, __ractx.v6, __ractx.v4))
}
