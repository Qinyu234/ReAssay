package world

func (__ractx *_rae49e0503Ctx) _rae49e0503IfInit18() {
	__ractx.v7 = __ractx.v5.Apply(__ractx.v1)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step20() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then19() {
	__ractx._rae49e0503Step20()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503If16() {
	__ractx._rae49e0503IfInit18()
	if __ractx._rae49e0503Cond17() {
		__ractx._rae49e0503Then19()
	}
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step21() {
	__ractx.v8, __ractx.v3 = __ractx.v2.Append("echo new > a.txt", []Pair{{Forward: __ractx.v5, Inverse: __ractx.v6}})
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond23() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step25() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then24() {
	__ractx._rae49e0503Step25()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503If22() {
	if __ractx._rae49e0503Cond23() {
		__ractx._rae49e0503Then24()
	}
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond27() bool {
	return __ractx.v8.Seq != 1
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step29() {
	__ractx.v0.Fatalf("seq = %d", __ractx.v8.Seq)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then28() {
	__ractx._rae49e0503Step29()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503If26() {
	if __ractx._rae49e0503Cond27() {
		__ractx._rae49e0503Then28()
	}
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond31() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rae49e0503Ctx) _rae49e0503IfInit32() {
	_, __ractx.v9 = __ractx.v2.Undo(__ractx.v1)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step34() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v9)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then33() {
	__ractx._rae49e0503Step34()
}
func (__ractx *_rae49e0503Ctx) _rae49e0503If30() {
	__ractx._rae49e0503IfInit32()
	if __ractx._rae49e0503Cond31() {
		__ractx._rae49e0503Then33()
	}
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step35() {
	__ractx.v10, __ractx.v3 = __ractx.v1.Read("a.txt")
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Cond37() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Step39() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rae49e0503Ctx) _rae49e0503Then38() {
	__ractx._rae49e0503Step39()
}
