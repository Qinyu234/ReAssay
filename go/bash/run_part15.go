package bash

func (__ractx *_ra5dea3cccCtx) _ra5dea3cccCond3() bool {
	return __ractx.v8 == ""
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccStep5() {
	__ractx.v8 = __ractx.v2
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccCond7() bool {
	return __ractx.v4 == ""
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccStep9() {
	__ractx.v4 = __ractx.v2
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccThen8() {
	__ractx._ra5dea3cccStep9()
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccIf6() {
	if __ractx._ra5dea3cccCond7() {
		__ractx._ra5dea3cccThen8()
	}
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccThen4() {
	__ractx._ra5dea3cccStep5()
	__ractx._ra5dea3cccIf6()
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccIf2() {
	if __ractx._ra5dea3cccCond3() {
		__ractx._ra5dea3cccThen4()
	}
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccStep10() {
	__ractx.v9, __ractx.v10, __ractx.v11 = __ractx.v3.Locate(__ractx.v3.Resolve(__ractx.v2, __ractx.v8))
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccCond12() bool {
	return !__ractx.v11
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccThen13() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = "", nil, noSuch(__ractx.v4)
		panic(_ra5dea3cccReturn)
	}
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccIf11() {
	if __ractx._ra5dea3cccCond12() {
		__ractx._ra5dea3cccThen13()
	}
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccCase15() bool {
	return __ractx.t13 == LayerRoot
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccCaseBody16() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = __ractx.v3.Owner+"/\n", nil, nil
		panic(_ra5dea3cccReturn)
	}
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccCase17() bool {
	return __ractx.t13 == LayerAccount
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccCaseBody18() {
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = __ractx.v3.Project+"/\n", nil, nil
		panic(_ra5dea3cccReturn)
	}
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccSwitchEnd19() {
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccCase20() {
	if __ractx._ra5dea3cccCase17() {
		__ractx._ra5dea3cccCaseBody18()
		return
	} else {
		__ractx._ra5dea3cccSwitchEnd19()
	}
}
func (__ractx *_ra5dea3cccCtx) _ra5dea3cccCase21() {
	if __ractx._ra5dea3cccCase15() {
		__ractx._ra5dea3cccCaseBody16()
		return
	} else {
		__ractx._ra5dea3cccCase20()
	}
}
