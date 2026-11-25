package configuration_test

import (
	"os"
	"reflect"
)

func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen50() {
	__ractx._ra6c3ca0cdStep51()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf48() {
	if __ractx._ra6c3ca0cdCond49() {
		__ractx._ra6c3ca0cdThen50()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep52() {
	__ractx.v9, __ractx.v10, __ractx.v6 = __ractx.v3.Get(__ractx.v4.ID)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond54() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep56() {
	__ractx.v0.Fatalf("Get: %v", __ractx.v6)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen55() {
	__ractx._ra6c3ca0cdStep56()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf53() {
	if __ractx._ra6c3ca0cdCond54() {
		__ractx._ra6c3ca0cdThen55()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond58() bool {
	return !reflect.DeepEqual(__ractx.v9, __ractx.v4) || !reflect.DeepEqual(__ractx.v10, __ractx.v5)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep60() {
	__ractx.v0.Fatalf("Get = %+v / %+v", __ractx.v9, __ractx.v10)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen59() {
	__ractx._ra6c3ca0cdStep60()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf57() {
	if __ractx._ra6c3ca0cdCond58() {
		__ractx._ra6c3ca0cdThen59()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep61() {
	_, __ractx.v11, __ractx.v6 = __ractx.v3.Get(__ractx.v7.ID)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond63() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep65() {
	__ractx.v0.Fatalf("Get empty: %v", __ractx.v6)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen64() {
	__ractx._ra6c3ca0cdStep65()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf62() {
	if __ractx._ra6c3ca0cdCond63() {
		__ractx._ra6c3ca0cdThen64()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond67() bool {
	return __ractx.v11.Instructions == nil || __ractx.v11.Components == nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep69() {
	__ractx.v0.Fatalf("nil slices were not normalized: %+v", __ractx.v11)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen68() {
	__ractx._ra6c3ca0cdStep69()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf66() {
	if __ractx._ra6c3ca0cdCond67() {
		__ractx._ra6c3ca0cdThen68()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep70() {
	__ractx.v12, __ractx.v6 = os.Stat(__ractx.v2)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond72() bool {
	return __ractx.v6 != nil
}
