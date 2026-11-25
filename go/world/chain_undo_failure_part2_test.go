package world

func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Cond19() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step21() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Then20() {
	__ractx._ra5395a9a0Step21()
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0If18() {
	if __ractx._ra5395a9a0Cond19() {
		__ractx._ra5395a9a0Then20()
	}
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Cond23() bool {
	return __ractx.v7 == nil
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0IfInit24() {
	_, __ractx.v7 = __ractx.v2.UndoN(__ractx.v1, 2)
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step26() {
	__ractx.v0.Fatal("the second inverse is not applicable but the undo succeeded")
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Then25() {
	__ractx._ra5395a9a0Step26()
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0If22() {
	__ractx._ra5395a9a0IfInit24()
	if __ractx._ra5395a9a0Cond23() {
		__ractx._ra5395a9a0Then25()
	}
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step27() {
	__ractx.v8, __ractx.v3 = __ractx.v1.snapshot()
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Cond29() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step31() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Then30() {
	__ractx._ra5395a9a0Step31()
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0If28() {
	if __ractx._ra5395a9a0Cond29() {
		__ractx._ra5395a9a0Then30()
	}
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step32() {
	assertSnapshotsEqual(__ractx.v0, __ractx.v1, __ractx.v5, __ractx.v8, "a failed undo changed the world")
	__ractx.v9, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Cond34() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step36() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Then35() {
	__ractx._ra5395a9a0Step36()
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0If33() {
	if __ractx._ra5395a9a0Cond34() {
		__ractx._ra5395a9a0Then35()
	}
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Cond38() bool {
	return len(__ractx.v9) != len(__ractx.v6)
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step40() {
	__ractx.v0.Fatalf("a failed undo appended to the chain: %d records → %d records", len(__ractx.v6), len(__ractx.v9))
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Then39() {
	__ractx._ra5395a9a0Step40()
}
