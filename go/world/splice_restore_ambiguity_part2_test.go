package world

func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond19() bool {
	return string(__ractx.v5) != "ab--ab"
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step21() {
	__ractx.v0.Fatalf("file changed after the rejection: %q", __ractx.v5)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then20() {
	__ractx._rabcb33a83Step21()
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83If18() {
	if __ractx._rabcb33a83Cond19() {
		__ractx._rabcb33a83Then20()
	}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step22() {
	__ractx.v3.Hint = 4
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond24() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83IfInit25() {
	__ractx.v7 = __ractx.v3.Apply(__ractx.v1)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step27() {
	__ractx.v0.Fatalf("hint anchoring failed: %v", __ractx.v7)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then26() {
	__ractx._rabcb33a83Step27()
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83If23() {
	__ractx._rabcb33a83IfInit25()
	if __ractx._rabcb33a83Cond24() {
		__ractx._rabcb33a83Then26()
	}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step28() {
	__ractx.v5, __ractx.v6 = __ractx.v1.ReadBytes("p")
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond30() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step32() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then31() {
	__ractx._rabcb33a83Step32()
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83If29() {
	if __ractx._rabcb33a83Cond30() {
		__ractx._rabcb33a83Then31()
	}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond34() bool {
	return string(__ractx.v5) != "ab--Z"
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step36() {
	__ractx.v0.Fatalf("hint anchoring result = %q", __ractx.v5)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then35() {
	__ractx._rabcb33a83Step36()
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83If33() {
	if __ractx._rabcb33a83Cond34() {
		__ractx._rabcb33a83Then35()
	}
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Cond38() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83IfInit39() {
	__ractx.v8 = __ractx.v1.WriteBytes("p", []byte("ab--ab"))
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Step41() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_rabcb33a83Ctx) _rabcb33a83Then40() {
	__ractx._rabcb33a83Step41()
}
