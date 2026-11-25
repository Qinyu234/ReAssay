package bash

func (__ractx *_ra7d67df8Ctx) _ra7d67df8Else29() {
	__ractx._ra7d67df8Step30()
	__ractx._ra7d67df8If31()
	__ractx._ra7d67df8Step34()
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8CaseBody18() {
	__ractx._ra7d67df8Step19()
	__ractx._ra7d67df8If20()
	__ractx._ra7d67df8If23()
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case35() bool {
	return _ra7d67df8Any(func() bool {
		return __ractx.t28 == stepHead
	}, func() bool {
		return __ractx.t28 == stepWc
	}, func() bool {
		return __ractx.t28 == stepTouch
	}, func() bool {
		return __ractx.t28 == stepRm
	}, func() bool {
		return __ractx.t28 == stepRmdir
	}, func() bool {
		return __ractx.t28 == stepMkdir
	}, func() bool {
		return __ractx.t28 == stepSed
	})
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step37() {
	__ractx.v17, __ractx.v18 = __ractx.v0.Relative(__ractx.v2, __ractx.v1.path, __ractx.v3)
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond39() bool {
	return __ractx.v18 != nil
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then40() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v18
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If38() {
	if __ractx._ra7d67df8Cond39() {
		__ractx._ra7d67df8Then40()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step41() {
	__ractx.v7.path = __ractx.v17
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8CaseBody36() {
	__ractx._ra7d67df8Step37()
	__ractx._ra7d67df8If38()
	__ractx._ra7d67df8Step41()
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case42() bool {
	return __ractx.t28 == stepFind
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step44() {
	__ractx.v19, __ractx.v20 = __ractx.v0.Relative(__ractx.v2, __ractx.v1.path, __ractx.v3)
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Cond46() bool {
	return __ractx.v20 != nil
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Then47() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v20
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8If45() {
	if __ractx._ra7d67df8Cond46() {
		__ractx._ra7d67df8Then47()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step48() {
	__ractx.v7.path = __ractx.v19
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8CaseBody43() {
	__ractx._ra7d67df8Step44()
	__ractx._ra7d67df8If45()
	__ractx._ra7d67df8Step48()
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case49() bool {
	return __ractx.t28 == stepDiff
}
