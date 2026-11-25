package store

func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step12() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then11() {
	__ractx._ra2d91bb40Step12()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If9() {
	if __ractx._ra2d91bb40Cond10() {
		__ractx._ra2d91bb40Then11()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond14() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40IfInit15() {
	__ractx.v6 = __ractx.v3.Append(Event{Type: "spawn",
		Child: __ractx.v5.ID(), Depth: 1, Persona: "reviewer",
		Capability: "digest-abc", Warning: "some capabilities were narrowed"})
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step17() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then16() {
	__ractx._ra2d91bb40Step17()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If13() {
	__ractx._ra2d91bb40IfInit15()
	if __ractx._ra2d91bb40Cond14() {
		__ractx._ra2d91bb40Then16()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond19() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40IfInit20() {
	__ractx.v7 = __ractx.v2.Close()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step22() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then21() {
	__ractx._ra2d91bb40Step22()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If18() {
	__ractx._ra2d91bb40IfInit20()
	if __ractx._ra2d91bb40Cond19() {
		__ractx._ra2d91bb40Then21()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step23() {
	__ractx.v2 = openAt(__ractx.v0, __ractx.v1)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step24() {
	__ractx.v8, __ractx.v4 = __ractx.v2.Load(__ractx.v3.ID())
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond26() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step28() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then27() {
	__ractx._ra2d91bb40Step28()
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40If25() {
	if __ractx._ra2d91bb40Cond26() {
		__ractx._ra2d91bb40Then27()
	}
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Cond30() bool {
	return len(__ractx.v8.Events) != 1
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Step32() {
	__ractx.v0.Fatalf("read %d events, want 1", len(__ractx.v8.Events))
}
func (__ractx *_ra2d91bb40Ctx) _ra2d91bb40Then31() {
	__ractx._ra2d91bb40Step32()
}
