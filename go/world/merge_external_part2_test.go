package world

func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond18() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIfInit19() {
	__ractx.v6 = __ractx.v1.WriteBytes("a.txt", []byte("aaaX"))
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep21() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen20() {
	__ractx._rad6b45c5aStep21()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf17() {
	__ractx._rad6b45c5aIfInit19()
	if __ractx._rad6b45c5aCond18() {
		__ractx._rad6b45c5aThen20()
	}
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond23() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIfInit24() {
	__ractx.v7 = __ractx.v1.WriteBytes("c.txt", []byte("ccc"))
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep26() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen25() {
	__ractx._rad6b45c5aStep26()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf22() {
	__ractx._rad6b45c5aIfInit24()
	if __ractx._rad6b45c5aCond23() {
		__ractx._rad6b45c5aThen25()
	}
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond28() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIfInit29() {
	__ractx.v8 = __ractx.v1.Remove("b.txt")
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep31() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen30() {
	__ractx._rad6b45c5aStep31()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf27() {
	__ractx._rad6b45c5aIfInit29()
	if __ractx._rad6b45c5aCond28() {
		__ractx._rad6b45c5aThen30()
	}
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep32() {
	__ractx.v9, __ractx.v5 = __ractx.v1.Capture()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond34() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep36() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aThen35() {
	__ractx._rad6b45c5aStep36()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aIf33() {
	if __ractx._rad6b45c5aCond34() {
		__ractx._rad6b45c5aThen35()
	}
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aStep37() {
	__ractx.v10, __ractx.v5 = __ractx.v1.snapshot()
}
func (__ractx *_rad6b45c5aCtx) _rad6b45c5aCond39() bool {
	return __ractx.v5 != nil
}
