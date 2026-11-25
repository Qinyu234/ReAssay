package world

func (__ractx *_ra4067e956Ctx) _ra4067e956Step17() {
	__ractx.v6, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Cond19() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step21() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then20() {
	__ractx._ra4067e956Step21()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If18() {
	if __ractx._ra4067e956Cond19() {
		__ractx._ra4067e956Then20()
	}
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Cond23() bool {
	return len(__ractx.v6) != 4
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step25() {
	__ractx.v0.Fatalf("chain should have 4 records, has %d", len(__ractx.v6))
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then24() {
	__ractx._ra4067e956Step25()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If22() {
	if __ractx._ra4067e956Cond23() {
		__ractx._ra4067e956Then24()
	}
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step26() {
	__ractx.v7, __ractx.v8 = __ractx.v6[2], __ractx.v6[3]
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Cond28() bool {
	return __ractx.v7.Kind != KindUndo || __ractx.v8.Kind != KindUndo
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step30() {
	__ractx.v0.Fatalf("the last two records should both be undo records: %q, %q", __ractx.v7.Kind, __ractx.v8.Kind)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then29() {
	__ractx._ra4067e956Step30()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If27() {
	if __ractx._ra4067e956Cond28() {
		__ractx._ra4067e956Then29()
	}
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Cond32() bool {
	return __ractx.v7.Group == "" || __ractx.v8.Group == ""
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step34() {
	__ractx.v0.Fatalf("undo records landed in an empty group: %q, %q", __ractx.v7.Group, __ractx.v8.Group)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then33() {
	__ractx._ra4067e956Step34()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If31() {
	if __ractx._ra4067e956Cond32() {
		__ractx._ra4067e956Then33()
	}
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Cond36() bool {
	return __ractx.v7.Group == __ractx.v8.Group
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Step38() {
	__ractx.v0.Fatalf("two undos share group %q", __ractx.v7.Group)
}
func (__ractx *_ra4067e956Ctx) _ra4067e956Then37() {
	__ractx._ra4067e956Step38()
}
func (__ractx *_ra4067e956Ctx) _ra4067e956If35() {
	if __ractx._ra4067e956Cond36() {
		__ractx._ra4067e956Then37()
	}
}
