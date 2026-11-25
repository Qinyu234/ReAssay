package configuration_test

import (
	"errors"
	"reassay/configuration"
	"reflect"
)

func (__ractx *_ra741e9bddCtx) _ra741e9bddRange4() {
	__ractx._ra741e9bddRangeValue5()
	for _, __ractx.v3 = range __ractx.t14 {
		if _ra741e9bddRunLoop(1, func() {
			__ractx._ra741e9bddLoop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep18() {
	__ractx.v7, __ractx.v8, __ractx.v9 = __ractx.v1.Create("Draft", fullRevision())
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddCond20() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep22() {
	__ractx.v0.Fatalf("Create: %v", __ractx.v9)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddThen21() {
	__ractx._ra741e9bddStep22()
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddIf19() {
	if __ractx._ra741e9bddCond20() {
		__ractx._ra741e9bddThen21()
	}
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddCond24() bool {
	return !errors.Is(__ractx.v10, configuration.ErrInvalid)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddIfInit25() {
	_, _, __ractx.v10 = __ractx.v1.Publish(__ractx.v7.ID, 1, "Bad", __ractx.v2)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep27() {
	__ractx.v0.Fatalf("Publish unknown kind error = %v, want ErrInvalid", __ractx.v10)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddThen26() {
	__ractx._ra741e9bddStep27()
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddIf23() {
	__ractx._ra741e9bddIfInit25()
	if __ractx._ra741e9bddCond24() {
		__ractx._ra741e9bddThen26()
	}
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep28() {
	__ractx.v11, __ractx.v12, __ractx.v9 = __ractx.v1.Get(__ractx.v7.ID)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddCond30() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep32() {
	__ractx.v0.Fatalf("Get: %v", __ractx.v9)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddThen31() {
	__ractx._ra741e9bddStep32()
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddIf29() {
	if __ractx._ra741e9bddCond30() {
		__ractx._ra741e9bddThen31()
	}
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddCond34() bool {
	return __ractx.v11.LatestRevision != 1 || !reflect.DeepEqual(__ractx.v12, __ractx.v8)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddStep36() {
	__ractx.v0.Fatalf("failed Publish changed state: %+v / %+v", __ractx.v11, __ractx.v12)
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddThen35() {
	__ractx._ra741e9bddStep36()
}
func (__ractx *_ra741e9bddCtx) _ra741e9bddIf33() {
	if __ractx._ra741e9bddCond34() {
		__ractx._ra741e9bddThen35()
	}
}
