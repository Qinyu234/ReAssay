package world

func (__ractx *_ra76a8153Ctx) _ra76a8153Step20() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Then19() {
	__ractx._ra76a8153Step20()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153If16() {
	__ractx._ra76a8153IfInit18()
	if __ractx._ra76a8153Cond17() {
		__ractx._ra76a8153Then19()
	}
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step21() {
	__ractx.v7, __ractx.v8, __ractx.v2 = __ractx.v3.Interrupted()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Cond23() bool {
	return __ractx.v2 != nil || !__ractx.v8
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step25() {
	__ractx.v0.Fatalf("marker written but unreadable: ok=%v err=%v", __ractx.v8, __ractx.v2)
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Then24() {
	__ractx._ra76a8153Step25()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153If22() {
	if __ractx._ra76a8153Cond23() {
		__ractx._ra76a8153Then24()
	}
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Cond27() bool {
	return __ractx.v7.Cmd != "write a.txt"
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step29() {
	__ractx.v0.Fatalf("wrong command recorded: %q", __ractx.v7.Cmd)
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Then28() {
	__ractx._ra76a8153Step29()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153If26() {
	if __ractx._ra76a8153Cond27() {
		__ractx._ra76a8153Then28()
	}
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Cond31() bool {
	return __ractx.v7.At.IsZero()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step33() {
	__ractx.v0.Fatal("timestamp was not recorded")
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Then32() {
	__ractx._ra76a8153Step33()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153If30() {
	if __ractx._ra76a8153Cond31() {
		__ractx._ra76a8153Then32()
	}
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Cond35() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra76a8153Ctx) _ra76a8153IfInit36() {
	__ractx.v9 = __ractx.v3.End()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Step38() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Then37() {
	__ractx._ra76a8153Step38()
}
func (__ractx *_ra76a8153Ctx) _ra76a8153If34() {
	__ractx._ra76a8153IfInit36()
	if __ractx._ra76a8153Cond35() {
		__ractx._ra76a8153Then37()
	}
}
func (__ractx *_ra76a8153Ctx) _ra76a8153Cond40() bool {
	return __ractx.v11 != nil || __ractx.v10
}
