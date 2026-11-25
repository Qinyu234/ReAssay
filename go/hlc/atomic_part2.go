package hlc

import (
	"os"
	"runtime"
)

func (__ractx *_ra252e6061Ctx) _ra252e6061Cond17() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra252e6061Ctx) _ra252e6061IfInit18() {
	__ractx.v2 = __ractx.v4.Close()
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Then19() {
	{
		__ractx.v2 = __ractx.v2
		panic(_ra252e6061Return)
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061If16() {
	__ractx._ra252e6061IfInit18()
	if __ractx._ra252e6061Cond17() {
		__ractx._ra252e6061Then19()
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Cond21() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra252e6061Ctx) _ra252e6061IfInit22() {
	__ractx.v2 = os.Rename(__ractx.v5, __ractx.v0)
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Then23() {
	{
		__ractx.v2 = __ractx.v2
		panic(_ra252e6061Return)
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061If20() {
	__ractx._ra252e6061IfInit22()
	if __ractx._ra252e6061Cond21() {
		__ractx._ra252e6061Then23()
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Cond25() bool {
	return __ractx.v7 == nil
}
func (__ractx *_ra252e6061Ctx) _ra252e6061IfInit26() {
	__ractx.v6, __ractx.v7 = os.Open(__ractx.v3)
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Step28() {
	__ractx.v8 = __ractx.v6.Sync()
	_ = __ractx.v6.Close()
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Cond30() bool {
	return __ractx.v8 != nil && runtime.GOOS != "windows"
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Then31() {
	{
		__ractx.v2 = __ractx.v8
		panic(_ra252e6061Return)
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061If29() {
	if __ractx._ra252e6061Cond30() {
		__ractx._ra252e6061Then31()
	}
}
func (__ractx *_ra252e6061Ctx) _ra252e6061Then27() {
	__ractx._ra252e6061Step28()
	__ractx._ra252e6061If29()
}
func (__ractx *_ra252e6061Ctx) _ra252e6061If24() {
	__ractx._ra252e6061IfInit26()
	if __ractx._ra252e6061Cond25() {
		__ractx._ra252e6061Then27()
	}
}
