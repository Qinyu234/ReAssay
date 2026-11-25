package world

func (__ractx *_ra3b36174eCtx) _ra3b36174eStep20() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eThen19() {
	__ractx._ra3b36174eStep20()
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIf17() {
	if __ractx._ra3b36174eCond18() {
		__ractx._ra3b36174eThen19()
	}
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eCond22() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIfInit23() {
	_, __ractx.v7 = __ractx.v2.AppendAtom("rmdir d", "", "g1", 2, []Pair{__ractx.v6})
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eStep25() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eThen24() {
	__ractx._ra3b36174eStep25()
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIf21() {
	__ractx._ra3b36174eIfInit23()
	if __ractx._ra3b36174eCond22() {
		__ractx._ra3b36174eThen24()
	}
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eCond27() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIfInit28() {
	_, __ractx.v8 = __ractx.v2.UndoN(__ractx.v1, 2)
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eStep30() {
	__ractx.v0.Fatalf("the directory undo depending on the previous inverse was wrongly rejected: %v", __ractx.v8)
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eThen29() {
	__ractx._ra3b36174eStep30()
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIf26() {
	__ractx._ra3b36174eIfInit28()
	if __ractx._ra3b36174eCond27() {
		__ractx._ra3b36174eThen29()
	}
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eCond32() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIfInit33() {
	__ractx.v9, __ractx.v10 = __ractx.v1.IsDir("d")
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eStep35() {
	__ractx.v0.Fatal(__ractx.v10)
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eThen34() {
	__ractx._ra3b36174eStep35()
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eIf31() {
	__ractx._ra3b36174eIfInit33()
	if __ractx._ra3b36174eCond32() {
		__ractx._ra3b36174eThen34()
		return
	} else {
		__ractx._ra3b36174eElse36()
	}
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eCond38() bool {
	return __ractx.v9
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eStep40() {
	__ractx.v0.Fatal("d should not exist after undo")
}
func (__ractx *_ra3b36174eCtx) _ra3b36174eThen39() {
	__ractx._ra3b36174eStep40()
}
