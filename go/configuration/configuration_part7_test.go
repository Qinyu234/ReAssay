package configuration_test

import "encoding/json"

func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond116() bool {
	return __ractx.v23 == nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIfInit117() {
	__ractx.v23 = json.Unmarshal(__ractx.v18.Configurations[0]["revisions"], &__ractx.v22)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep119() {
	__ractx.v0.Fatalf("revisions decoded as object, want array")
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen118() {
	__ractx._ra6c3ca0cdStep119()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf115() {
	__ractx._ra6c3ca0cdIfInit117()
	if __ractx._ra6c3ca0cdCond116() {
		__ractx._ra6c3ca0cdThen118()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond121() bool {
	return __ractx.v25 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIfInit122() {
	__ractx.v25 = json.Unmarshal(__ractx.v18.Configurations[0]["revisions"], &__ractx.v24)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep124() {
	__ractx.v0.Fatalf("decode revisions: %v", __ractx.v25)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen123() {
	__ractx._ra6c3ca0cdStep124()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf120() {
	__ractx._ra6c3ca0cdIfInit122()
	if __ractx._ra6c3ca0cdCond121() {
		__ractx._ra6c3ca0cdThen123()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdRangeValue126() {
	__ractx.t34 = []string{"revision", "createdAt", "provider",
		"model", "persona", "instructions", "components", "budget", "params"}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond129() bool {
	return !__ractx.v27
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIfInit130() {
	_, __ractx.v27 = __ractx.v24[0][__ractx.v26]
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep132() {
	__ractx.v0.Fatalf("revision JSON lacks %q: %s", __ractx.v26, __ractx.v17)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen131() {
	__ractx._ra6c3ca0cdStep132()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf128() {
	__ractx._ra6c3ca0cdIfInit130()
	if __ractx._ra6c3ca0cdCond129() {
		__ractx._ra6c3ca0cdThen131()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdLoop127() {
	__ractx._ra6c3ca0cdIf128()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdRange125() {
	__ractx._ra6c3ca0cdRangeValue126()
	for _, __ractx.v26 = range __ractx.t34 {
		if _ra6c3ca0cdRunLoop(2, func() {
			__ractx._ra6c3ca0cdLoop127()
		}) {
			return
		}
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond134() bool {
	return __ractx.v28 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIfInit135() {
	__ractx.v28 = __ractx.v3.Close()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep137() {
	__ractx.v0.Fatalf("Close: %v", __ractx.v28)
}
