package configuration_test

import "encoding/json"

func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond95() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep97() {
	__ractx.v0.Fatalf("ReadFile: %v", __ractx.v6)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen96() {
	__ractx._ra6c3ca0cdStep97()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf94() {
	if __ractx._ra6c3ca0cdCond95() {
		__ractx._ra6c3ca0cdThen96()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond99() bool {
	return __ractx.v19 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIfInit100() {
	__ractx.v19 = json.Unmarshal(__ractx.v17, &__ractx.v18)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep102() {
	__ractx.v0.Fatalf("decode file: %v", __ractx.v19)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen101() {
	__ractx._ra6c3ca0cdStep102()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf98() {
	__ractx._ra6c3ca0cdIfInit100()
	if __ractx._ra6c3ca0cdCond99() {
		__ractx._ra6c3ca0cdThen101()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond104() bool {
	return len(__ractx.v18.Configurations) != 2
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep106() {
	__ractx.v0.Fatalf("file configurations = %d", len(__ractx.v18.Configurations))
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen105() {
	__ractx._ra6c3ca0cdStep106()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf103() {
	if __ractx._ra6c3ca0cdCond104() {
		__ractx._ra6c3ca0cdThen105()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdRangeValue108() {
	__ractx.t33 = []string{"id", "name", "latestRevision", "createdAt", "updatedAt", "revisions"}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond111() bool {
	return !__ractx.v21
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIfInit112() {
	_, __ractx.v21 = __ractx.v18.Configurations[0][__ractx.v20]
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep114() {
	__ractx.v0.Fatalf("configuration JSON lacks %q: %s", __ractx.v20, __ractx.v17)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen113() {
	__ractx._ra6c3ca0cdStep114()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf110() {
	__ractx._ra6c3ca0cdIfInit112()
	if __ractx._ra6c3ca0cdCond111() {
		__ractx._ra6c3ca0cdThen113()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdLoop109() {
	__ractx._ra6c3ca0cdIf110()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdRange107() {
	__ractx._ra6c3ca0cdRangeValue108()
	for _, __ractx.v20 = range __ractx.t33 {
		if _ra6c3ca0cdRunLoop(1, func() {
			__ractx._ra6c3ca0cdLoop109()
		}) {
			return
		}
	}
}
