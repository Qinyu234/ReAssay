package world

func (__ractx *_rab1119f8bCtx) _rab1119f8bCond16() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIfInit17() {
	__ractx.v7 = __ractx.v1.Rename("old1.txt", "new1.txt")
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bStep19() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bThen18() {
	__ractx._rab1119f8bStep19()
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIf15() {
	__ractx._rab1119f8bIfInit17()
	if __ractx._rab1119f8bCond16() {
		__ractx._rab1119f8bThen18()
	}
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bCond21() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIfInit22() {
	__ractx.v8 = __ractx.v1.Rename("old2.txt", "new2.txt")
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bStep24() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bThen23() {
	__ractx._rab1119f8bStep24()
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIf20() {
	__ractx._rab1119f8bIfInit22()
	if __ractx._rab1119f8bCond21() {
		__ractx._rab1119f8bThen23()
	}
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bCond26() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIfInit27() {
	__ractx.v9 = __ractx.v1.WriteBytes("edit.txt", []byte("after\n"))
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bStep29() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bThen28() {
	__ractx._rab1119f8bStep29()
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIf25() {
	__ractx._rab1119f8bIfInit27()
	if __ractx._rab1119f8bCond26() {
		__ractx._rab1119f8bThen28()
	}
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bCond31() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIfInit32() {
	__ractx.v10 = __ractx.v1.WriteBytes("added.txt", []byte("added\n"))
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bStep34() {
	__ractx.v0.Fatal(__ractx.v10)
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bThen33() {
	__ractx._rab1119f8bStep34()
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIf30() {
	__ractx._rab1119f8bIfInit32()
	if __ractx._rab1119f8bCond31() {
		__ractx._rab1119f8bThen33()
	}
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bCond36() bool {
	return __ractx.v11 != nil
}
func (__ractx *_rab1119f8bCtx) _rab1119f8bIfInit37() {
	__ractx.v11 = __ractx.v1.Remove("z.txt")
}
