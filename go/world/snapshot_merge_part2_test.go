package world

func (__ractx *_rad40ee158Ctx) _rad40ee158Step17() {
	__ractx.v5, __ractx.v6 = __ractx.v1.Capture()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step21() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then20() {
	__ractx._rad40ee158Step21()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If18() {
	if __ractx._rad40ee158Cond19() {
		__ractx._rad40ee158Then20()
	}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond23() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rad40ee158Ctx) _rad40ee158IfInit24() {
	__ractx.v7 = __ractx.v1.WriteBytes("new.txt", []byte("new"))
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step26() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then25() {
	__ractx._rad40ee158Step26()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If22() {
	__ractx._rad40ee158IfInit24()
	if __ractx._rad40ee158Cond23() {
		__ractx._rad40ee158Then25()
	}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond28() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rad40ee158Ctx) _rad40ee158IfInit29() {
	__ractx.v8 = __ractx.v1.WriteBytes("edit.txt", []byte("new content"))
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step31() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then30() {
	__ractx._rad40ee158Step31()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If27() {
	__ractx._rad40ee158IfInit29()
	if __ractx._rad40ee158Cond28() {
		__ractx._rad40ee158Then30()
	}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond33() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rad40ee158Ctx) _rad40ee158IfInit34() {
	__ractx.v9 = __ractx.v1.Remove("gone.txt")
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step36() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Then35() {
	__ractx._rad40ee158Step36()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158If32() {
	__ractx._rad40ee158IfInit34()
	if __ractx._rad40ee158Cond33() {
		__ractx._rad40ee158Then35()
	}
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Step37() {
	__ractx.v10, __ractx.v6 = __ractx.v1.Capture()
}
func (__ractx *_rad40ee158Ctx) _rad40ee158Cond39() bool {
	return __ractx.v6 != nil
}
