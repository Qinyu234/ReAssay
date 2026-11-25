package bash

func (__ractx *_ra7d67df8Ctx) _ra7d67df8Range9() {
	__ractx._ra7d67df8RangeValue10()
	for __ractx.v9, __ractx.v10 = range __ractx.t29 {
		if _ra7d67df8RunLoop(1, func() {
			__ractx._ra7d67df8Loop11()
		}) {
			return
		}
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8CaseBody7() {
	__ractx._ra7d67df8Step8()
	__ractx._ra7d67df8Range9()
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case17() bool {
	return __ractx.t28 == stepGrep
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step19() {
	__ractx.v13, _, __ractx.v14 = __ractx.v0.Locate(__ractx.v2)
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond21() bool {
	return !__ractx.v14
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then22() {
	{
		__ractx.t5, __ractx.t6 = nil, noSuch(__ractx.v2)
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If20() {
	if __ractx._ra7d67df8Cond21() {
		__ractx._ra7d67df8Then22()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond24() bool {
	return __ractx.v1.glob == ""
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond27() bool {
	return __ractx.v13 != LayerTree
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then28() {
	{
		__ractx.t5, __ractx.t6 = nil, noSuch(__ractx.v2)
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If26() {
	if __ractx._ra7d67df8Cond27() {
		__ractx._ra7d67df8Then28()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then25() {
	__ractx._ra7d67df8If26()
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If23() {
	if __ractx._ra7d67df8Cond24() {
		__ractx._ra7d67df8Then25()
		return
	} else {
		__ractx._ra7d67df8Else29()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step30() {
	__ractx.v15, __ractx.v16 = __ractx.v0.Glob(__ractx.v2, __ractx.v1.glob)
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond32() bool {
	return __ractx.v16 != nil
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then33() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v16
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If31() {
	if __ractx._ra7d67df8Cond32() {
		__ractx._ra7d67df8Then33()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step34() {
	__ractx.v7.glob = __ractx.v15
}
