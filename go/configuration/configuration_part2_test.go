package configuration_test

import "strings"

func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond6() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep8() {
	__ractx.v0.Fatalf("Create Alpha: %v", __ractx.v6)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen7() {
	__ractx._ra6c3ca0cdStep8()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf5() {
	if __ractx._ra6c3ca0cdCond6() {
		__ractx._ra6c3ca0cdThen7()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond10() bool {
	return !strings.HasPrefix(__ractx.v4.ID, "configuration_")
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep12() {
	__ractx.v0.Fatalf("id = %q", __ractx.v4.ID)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen11() {
	__ractx._ra6c3ca0cdStep12()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf9() {
	if __ractx._ra6c3ca0cdCond10() {
		__ractx._ra6c3ca0cdThen11()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond14() bool {
	return len(strings.TrimPrefix(__ractx.v4.ID, "configuration_")) != 16
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep16() {
	__ractx.v0.Fatalf("id %q does not contain 16 hex characters", __ractx.v4.ID)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen15() {
	__ractx._ra6c3ca0cdStep16()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf13() {
	if __ractx._ra6c3ca0cdCond14() {
		__ractx._ra6c3ca0cdThen15()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond18() bool {
	return __ractx.v4.LatestRevision != 1 || __ractx.v5.Revision != 1
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep20() {
	__ractx.v0.Fatalf("first = %+v revision = %+v", __ractx.v4, __ractx.v5)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen19() {
	__ractx._ra6c3ca0cdStep20()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf17() {
	if __ractx._ra6c3ca0cdCond18() {
		__ractx._ra6c3ca0cdThen19()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond22() bool {
	return __ractx.v4.CreatedAt == 0 || __ractx.v4.UpdatedAt != __ractx.v4.CreatedAt
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep24() {
	__ractx.v0.Fatalf("timestamps = %d/%d", __ractx.v4.CreatedAt, __ractx.v4.UpdatedAt)
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdThen23() {
	__ractx._ra6c3ca0cdStep24()
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdIf21() {
	if __ractx._ra6c3ca0cdCond22() {
		__ractx._ra6c3ca0cdThen23()
	}
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdCond26() bool {
	return __ractx.v5.CreatedAt != __ractx.v4.CreatedAt
}
func (__ractx *_ra6c3ca0cdCtx) _ra6c3ca0cdStep28() {
	__ractx.v0.Fatalf("revision timestamp = %d, config timestamp = %d", __ractx.v5.CreatedAt, __ractx.v4.CreatedAt)
}
