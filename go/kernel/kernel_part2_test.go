package kernel

func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step18() {
	__ractx.v0.Fatalf("content = %q", __ractx.v4)
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Then17() {
	__ractx._ra7bd21072Step18()
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072If14() {
	__ractx._ra7bd21072IfInit16()
	if __ractx._ra7bd21072Cond15() {
		__ractx._ra7bd21072Then17()
	}
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step19() {
	__ractx.v5, __ractx.v3 = __ractx.v1.Chain().Records()
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Cond21() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step23() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Then22() {
	__ractx._ra7bd21072Step23()
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072If20() {
	if __ractx._ra7bd21072Cond21() {
		__ractx._ra7bd21072Then22()
	}
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Cond25() bool {
	return len(__ractx.v5) != 1
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step27() {
	__ractx.v0.Fatalf("%d records on the chain, want 1", len(__ractx.v5))
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Then26() {
	__ractx._ra7bd21072Step27()
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072If24() {
	if __ractx._ra7bd21072Cond25() {
		__ractx._ra7bd21072Then26()
	}
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step28() {
	__ractx.v6 = __ractx.v5[0]
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Cond30() bool {
	return __ractx.v6.Actor != string(ActorHuman)
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step32() {
	__ractx.v0.Fatalf("actor = %q", __ractx.v6.Actor)
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Then31() {
	__ractx._ra7bd21072Step32()
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072If29() {
	if __ractx._ra7bd21072Cond30() {
		__ractx._ra7bd21072Then31()
	}
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Cond34() bool {
	return __ractx.v6.Stamp != __ractx.v2.Stamp
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step36() {
	__ractx.v0.Fatalf("receipt stamp %q does not match record stamp %q", __ractx.v2.Stamp, __ractx.v6.Stamp)
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Then35() {
	__ractx._ra7bd21072Step36()
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072If33() {
	if __ractx._ra7bd21072Cond34() {
		__ractx._ra7bd21072Then35()
	}
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Cond38() bool {
	return __ractx.v7 != nil
}
