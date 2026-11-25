package configuration_test

import "reflect"

func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen136() {
	__ractx._ra6c3ca0cdStep137()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf133() {
	__ractx._ra6c3ca0cdIfInit135()
	if __ractx._ra6c3ca0cdCond134() {
		__ractx._ra6c3ca0cdThen136()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep138() {
	__ractx.v29 = openStore(__ractx.v0, __ractx.v2)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep139() {
	__ractx.v30, __ractx.v31, __ractx.v6 = __ractx.v29.Get(__ractx.v4.ID)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond141() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep143() {
	__ractx.v0.Fatalf("Get after reopen: %v", __ractx.v6)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen142() {
	__ractx._ra6c3ca0cdStep143()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf140() {
	if __ractx._ra6c3ca0cdCond141() {
		__ractx._ra6c3ca0cdThen142()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond145() bool {
	return !reflect.DeepEqual(__ractx.v30, __ractx.v4) || !reflect.DeepEqual(__ractx.v31, __ractx.v5)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep147() {
	__ractx.v0.Fatalf("after reopen = %+v / %+v", __ractx.v30, __ractx.v31)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen146() {
	__ractx._ra6c3ca0cdStep147()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf144() {
	if __ractx._ra6c3ca0cdCond145() {
		__ractx._ra6c3ca0cdThen146()
	}
}
