package store

func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Then15() {
	__ractx._rad4a4d484Step16()
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484If13() {
	if __ractx._rad4a4d484Cond14() {
		__ractx._rad4a4d484Then15()
	}
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step17() {
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v8.Header, parent: "", root: __ractx.v2.ID(), depth: 0, kind: "root"})
	__ractx.v9, __ractx.v3 = __ractx.v1.List()
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Cond19() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step21() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Then20() {
	__ractx._rad4a4d484Step21()
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484If18() {
	if __ractx._rad4a4d484Cond19() {
		__ractx._rad4a4d484Then20()
	}
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Cond23() bool {
	return len(__ractx.v9) != 1
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step25() {
	__ractx.v0.Fatalf("List returned %d sessions, want 1", len(__ractx.v9))
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Then24() {
	__ractx._rad4a4d484Step25()
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484If22() {
	if __ractx._rad4a4d484Cond23() {
		__ractx._rad4a4d484Then24()
	}
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step26() {
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v9[0].Header, parent: "", root: __ractx.v2.ID(), depth: 0, kind: "root"})
	__ractx.v10, __ractx.v3 = __ractx.v1.Resume(`/work/root`, "deepseek", "flash")
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Cond28() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step30() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Then29() {
	__ractx._rad4a4d484Step30()
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484If27() {
	if __ractx._rad4a4d484Cond28() {
		__ractx._rad4a4d484Then29()
	}
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Cond32() bool {
	return __ractx.v10.ID() != __ractx.v2.ID()
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step34() {
	__ractx.v0.Fatalf("Resume returned %s, want %s", __ractx.v10.ID(), __ractx.v2.ID())
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Then33() {
	__ractx._rad4a4d484Step34()
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484If31() {
	if __ractx._rad4a4d484Cond32() {
		__ractx._rad4a4d484Then33()
	}
}
func (__ractx *_rad4a4d484Ctx) _rad4a4d484Step35() {
	assertLineage(assertLineageArgs{t: __ractx.v0,
		header: __ractx.v10.Header, parent: "", root: __ractx.v2.ID(), depth: 0, kind: "root"})
}
