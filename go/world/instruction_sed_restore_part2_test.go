package world

func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44IfInit19() {
	__ractx.v7 = __ractx.v1.WriteBytes("a.txt", []byte("a\nN\nX\nc\n"))
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Step21() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Then20() {
	__ractx._rab3fc3f44Step21()
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44If17() {
	__ractx._rab3fc3f44IfInit19()
	if __ractx._rab3fc3f44Cond18() {
		__ractx._rab3fc3f44Then20()
	}
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Cond23() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44IfInit24() {
	__ractx.v8 = __ractx.v4.Apply(__ractx.v1)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Step26() {
	__ractx.v0.Fatalf("inverse: %v", __ractx.v8)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Then25() {
	__ractx._rab3fc3f44Step26()
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44If22() {
	__ractx._rab3fc3f44IfInit24()
	if __ractx._rab3fc3f44Cond23() {
		__ractx._rab3fc3f44Then25()
	}
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Step27() {
	__ractx.v9, __ractx.v5 = __ractx.v1.Read("a.txt")
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Cond29() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Step31() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Then30() {
	__ractx._rab3fc3f44Step31()
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44If28() {
	if __ractx._rab3fc3f44Cond29() {
		__ractx._rab3fc3f44Then30()
	}
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Cond33() bool {
	return __ractx.v9 != __ractx.v10
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44IfInit34() {
	__ractx.v10 = "a\nN\nb\nc\n"
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Step36() {
	__ractx.v0.Fatalf("restore landed on the wrong lines:\ngot  %q\nwant %q", __ractx.v9, __ractx.v10)
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44Then35() {
	__ractx._rab3fc3f44Step36()
}
func (__ractx *_rab3fc3f44Ctx) _rab3fc3f44If32() {
	__ractx._rab3fc3f44IfInit34()
	if __ractx._rab3fc3f44Cond33() {
		__ractx._rab3fc3f44Then35()
	}
}
func (__ractx *_rab3fc3f44Ctx) execute() {
	__ractx._rab3fc3f44Step1()
	__ractx._rab3fc3f44If2()
	__ractx._rab3fc3f44Step7()
	__ractx._rab3fc3f44If8()
	__ractx._rab3fc3f44If12()
	__ractx._rab3fc3f44If17()
	__ractx._rab3fc3f44If22()
	__ractx._rab3fc3f44Step27()
	__ractx._rab3fc3f44If28()
	__ractx._rab3fc3f44If32()
}

var _rab3fc3f44Return = &struct{}{}
