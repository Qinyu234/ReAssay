package store

func (__ractx *_racff9f2f7Ctx) _racff9f2f7If17() {
	__ractx._racff9f2f7IfInit19()
	if __ractx._racff9f2f7Cond18() {
		__ractx._racff9f2f7Then20()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step22() {
	__ractx.v8, __ractx.v3 = Open(__ractx.v1)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond24() bool {
	return __ractx.v3 != nil
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step26() {
	__ractx.v0.Fatalf("open legacy database: %v", __ractx.v3)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then25() {
	__ractx._racff9f2f7Step26()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If23() {
	if __ractx._racff9f2f7Cond24() {
		__ractx._racff9f2f7Then25()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step27() {
	__ractx.v9, __ractx.v3 = __ractx.v8.Load("s1")
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond29() bool {
	return __ractx.v3 != nil
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step31() {
	__ractx.v0.Fatalf("read legacy session: %v", __ractx.v3)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then30() {
	__ractx._racff9f2f7Step31()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If28() {
	if __ractx._racff9f2f7Cond29() {
		__ractx._racff9f2f7Then30()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step32() {
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v9.Header, parent: "", root: "s1", depth: 0, kind: "root"})
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond34() bool {
	return __ractx.v9.Header.CreatedAt != 1000
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step36() {
	__ractx.v0.Fatalf("legacy session timestamp = %d, want 1000", __ractx.v9.Header.CreatedAt)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then35() {
	__ractx._racff9f2f7Step36()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If33() {
	if __ractx._racff9f2f7Cond34() {
		__ractx._racff9f2f7Then35()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond38() bool {
	return len(__ractx.v9.Events) != 1 || __ractx.v9.Events[0].Content != "legacy event"
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step40() {
	__ractx.v0.Fatalf("legacy session events = %+v", __ractx.v9.Events)
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Then39() {
	__ractx._racff9f2f7Step40()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7If37() {
	if __ractx._racff9f2f7Cond38() {
		__ractx._racff9f2f7Then39()
	}
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Cond42() bool {
	return __ractx.v9.Killed()
}
func (__ractx *_racff9f2f7Ctx) _racff9f2f7Step44() {
	__ractx.v0.Fatal("the legacy session should not be killed")
}
