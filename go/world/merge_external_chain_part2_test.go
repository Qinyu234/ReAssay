package world

func (__ractx *_rab0520a13Ctx) _rab0520a13Cond18() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rab0520a13Ctx) _rab0520a13IfInit19() {
	__ractx.v7 = __ractx.v1.WriteBytes("code.txt", []byte("line 1\nline two\n"))
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step21() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then20() {
	__ractx._rab0520a13Step21()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If17() {
	__ractx._rab0520a13IfInit19()
	if __ractx._rab0520a13Cond18() {
		__ractx._rab0520a13Then20()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step22() {
	__ractx.v8, __ractx.v3 = __ractx.v1.Capture()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond24() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step26() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then25() {
	__ractx._rab0520a13Step26()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If23() {
	if __ractx._rab0520a13Cond24() {
		__ractx._rab0520a13Then25()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step27() {
	__ractx.v9, __ractx.v3 = __ractx.v1.MergeExternal(__ractx.v6, __ractx.v8)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond29() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step31() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then30() {
	__ractx._rab0520a13Step31()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If28() {
	if __ractx._rab0520a13Cond29() {
		__ractx._rab0520a13Then30()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond33() bool {
	return len(__ractx.v9) != 1 || __ractx.v9[0].Forward.Kind != KindSplice
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step35() {
	__ractx.v0.Fatalf("pairs = %+v, want a single splice", __ractx.v9)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then34() {
	__ractx._rab0520a13Step35()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If32() {
	if __ractx._rab0520a13Cond33() {
		__ractx._rab0520a13Then34()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond37() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rab0520a13Ctx) _rab0520a13IfInit38() {
	_, __ractx.v10 = __ractx.v2.AppendAtom("formatter", "", "g1", 1, __ractx.v9)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step40() {
	__ractx.v0.Fatal(__ractx.v10)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then39() {
	__ractx._rab0520a13Step40()
}
