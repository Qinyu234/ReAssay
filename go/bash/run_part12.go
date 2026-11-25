package bash

func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step51() {
	__ractx.v21, __ractx.v22 = __ractx.v0.Relative(__ractx.v2, __ractx.v1.src, __ractx.v1.src)
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond53() bool {
	return __ractx.v22 != nil
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then54() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v22
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If52() {
	if __ractx._ra7d67df8Cond53() {
		__ractx._ra7d67df8Then54()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step55() {
	__ractx.v23, __ractx.v22 = __ractx.v0.Relative(__ractx.v2, __ractx.v1.dst, __ractx.v4)
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond57() bool {
	return __ractx.v22 != nil
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then58() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v22
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If56() {
	if __ractx._ra7d67df8Cond57() {
		__ractx._ra7d67df8Then58()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step59() {
	__ractx.v7.src, __ractx.v7.dst = __ractx.v21, __ractx.v23
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8CaseBody50() {
	__ractx._ra7d67df8Step51()
	__ractx._ra7d67df8If52()
	__ractx._ra7d67df8Step55()
	__ractx._ra7d67df8If56()
	__ractx._ra7d67df8Step59()
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case60() bool {
	return _ra7d67df8Any(func() bool {
		return __ractx.t28 == stepCp
	}, func() bool {
		return __ractx.t28 == stepMv
	})
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step62() {
	__ractx.v24, __ractx.v25 = __ractx.v0.Relative(__ractx.v2, __ractx.v1.src, __ractx.v1.src)
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond64() bool {
	return __ractx.v25 != nil
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then65() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v25
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If63() {
	if __ractx._ra7d67df8Cond64() {
		__ractx._ra7d67df8Then65()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step66() {
	__ractx.v26, __ractx.v25 = __ractx.v0.Relative(__ractx.v2, __ractx.v1.dst, __ractx.v4)
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond68() bool {
	return __ractx.v25 != nil
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then69() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v25
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If67() {
	if __ractx._ra7d67df8Cond68() {
		__ractx._ra7d67df8Then69()
	}
}
