package modelserver

import "reassay/store"

func (__ractx *_ra42bc189aCtx) _ra42bc189aIf9() {
	if __ractx._ra42bc189aCond10() {
		__ractx._ra42bc189aThen11()
	}
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aCond13() bool {
	return __ractx.v8.ID == __ractx.v7
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aCond16() bool {
	return __ractx.v8.RequestDigest != ""
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aThen17() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v8.RequestDigest, nil
		panic(_ra42bc189aReturn)
	}
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aIf15() {
	if __ractx._ra42bc189aCond16() {
		__ractx._ra42bc189aThen17()
	}
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aThen14() {
	__ractx._ra42bc189aIf15()
	{
		__ractx.t3, __ractx.t4 = __ractx.v8.ContextDigest, nil
		panic(_ra42bc189aReturn)
	}
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aIf12() {
	if __ractx._ra42bc189aCond13() {
		__ractx._ra42bc189aThen14()
	}
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aLoop8() {
	__ractx._ra42bc189aIf9()
	__ractx._ra42bc189aIf12()
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aRange6() {
	__ractx._ra42bc189aRangeValue7()
	for _, __ractx.v8 = range __ractx.t12 {
		if _ra42bc189aRunLoop(1, func() {
			__ractx._ra42bc189aLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aStep18() {
	__ractx.v9 = requestDigest(__ractx.v2)
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aCond20() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aIfInit21() {
	__ractx.v10 = appendEventOnce(__ractx.v0.sessions, __ractx.v1,
		store.Event{ID: __ractx.v7, Type: "context", Dir: "out",
			ContextDigest: __ractx.v9, PrefixDigest: __ractx.v5, RequestDigest: __ractx.v9})
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aThen22() {
	{
		__ractx.t3, __ractx.t4 = "", storeError(__ractx.v10)
		panic(_ra42bc189aReturn)
	}
}
func (__ractx *_ra42bc189aCtx) _ra42bc189aIf19() {
	__ractx._ra42bc189aIfInit21()
	if __ractx._ra42bc189aCond20() {
		__ractx._ra42bc189aThen22()
	}
}
func (__ractx *_ra42bc189aCtx) execute() {
	__ractx._ra42bc189aStep1()
	__ractx._ra42bc189aIf2()
	__ractx._ra42bc189aStep5()
	__ractx._ra42bc189aRange6()
	__ractx._ra42bc189aStep18()
	__ractx._ra42bc189aIf19()
	{
		__ractx.t3, __ractx.t4 = __ractx.v9, nil
		panic(_ra42bc189aReturn)
	}
}

var _ra42bc189aReturn = &struct{}{}
