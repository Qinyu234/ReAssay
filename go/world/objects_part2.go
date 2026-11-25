package world

import (
	"os"
	"path/filepath"
)

func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Then13() {
	__ractx._ra5df41ef8Step14()
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8If11() {
	if __ractx._ra5df41ef8Cond12() {
		__ractx._ra5df41ef8Then13()
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Step15() {
	__ractx.v11 = filepath.Dir(__ractx.v5)
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Cond17() bool {
	return __ractx.v12 != nil
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8IfInit18() {
	__ractx.v12 = os.MkdirAll(__ractx.v11, 0o755)
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Then19() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v12
		panic(_ra5df41ef8Return)
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8If16() {
	__ractx._ra5df41ef8IfInit18()
	if __ractx._ra5df41ef8Cond17() {
		__ractx._ra5df41ef8Then19()
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Step20() {
	__ractx.v13, __ractx.v9 = os.CreateTemp(__ractx.v11, "blob-*")
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Cond22() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Then23() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v9
		panic(_ra5df41ef8Return)
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8If21() {
	if __ractx._ra5df41ef8Cond22() {
		__ractx._ra5df41ef8Then23()
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Step24() {
	__ractx.v14 = __ractx.v13.Name()
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Cond26() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8IfInit27() {
	_, __ractx.v15 = __ractx.v13.Write(__ractx.v7)
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Step29() {
	__ractx.v13.Close()
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Then28() {
	__ractx._ra5df41ef8Step29()
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v15
		panic(_ra5df41ef8Return)
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8If25() {
	__ractx._ra5df41ef8IfInit27()
	if __ractx._ra5df41ef8Cond26() {
		__ractx._ra5df41ef8Then28()
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Cond31() bool {
	return __ractx.v16 != nil
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8IfInit32() {
	__ractx.v16 = __ractx.v13.Close()
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Then33() {
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v16
		panic(_ra5df41ef8Return)
	}
}
