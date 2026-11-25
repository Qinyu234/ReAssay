package persona

import "errors"

func (__ractx *_ra9335b1afCtx) _ra9335b1afStep26() {
	__ractx.v0.Fatalf("read the old revision: %v", __ractx.v3)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afThen25() {
	__ractx._ra9335b1afStep26()
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIf23() {
	if __ractx._ra9335b1afCond24() {
		__ractx._ra9335b1afThen25()
	}
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afCond28() bool {
	return __ractx.v6.Instructions != "read before editing."
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep30() {
	__ractx.v0.Fatalf("the old revision was overwritten: %q", __ractx.v6.Instructions)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afThen29() {
	__ractx._ra9335b1afStep30()
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIf27() {
	if __ractx._ra9335b1afCond28() {
		__ractx._ra9335b1afThen29()
	}
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep31() {
	__ractx.v7, __ractx.v3 = __ractx.v1.Skill("custom", 0)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afCond33() bool {
	return _raAny(func() bool {
		return __ractx.v3 != nil
	}, func() bool {
		return __ractx.v7.Revision != 2
	}, func() bool {
		return __ractx.v7.Instructions != "new instructions."
	})
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep35() {
	__ractx.v0.Fatalf("latest revision = %+v, %v", __ractx.v7, __ractx.v3)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afThen34() {
	__ractx._ra9335b1afStep35()
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIf32() {
	if __ractx._ra9335b1afCond33() {
		__ractx._ra9335b1afThen34()
	}
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afCond37() bool {
	return !errors.Is(__ractx.v8, ErrConflict)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIfInit38() {
	_, __ractx.v8 = __ractx.v1.PublishSkill(testSkill("custom"), 1)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep40() {
	__ractx.v0.Fatalf("a stale expected value should conflict, got %v", __ractx.v8)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afThen39() {
	__ractx._ra9335b1afStep40()
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIf36() {
	__ractx._ra9335b1afIfInit38()
	if __ractx._ra9335b1afCond37() {
		__ractx._ra9335b1afThen39()
	}
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afCond42() bool {
	return !errors.Is(__ractx.v9, ErrConflict)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIfInit43() {
	_, __ractx.v9 = __ractx.v1.PublishSkill(testSkill("custom"), 0)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afStep45() {
	__ractx.v0.Fatalf("expected=0 with an existing id should conflict, got %v", __ractx.v9)
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afThen44() {
	__ractx._ra9335b1afStep45()
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afIf41() {
	__ractx._ra9335b1afIfInit43()
	if __ractx._ra9335b1afCond42() {
		__ractx._ra9335b1afThen44()
	}
}
func (__ractx *_ra9335b1afCtx) _ra9335b1afCond47() bool {
	return !errors.Is(__ractx.v10, ErrNotFound)
}
