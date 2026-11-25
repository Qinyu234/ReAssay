package world

import (
	"os"
	"strings"
)

func (__ractx *_ra34a3272eCtx) _ra34a3272eThen4() {
	__ractx._ra34a3272eStep5()
	__ractx._ra34a3272eIf6()
	__ractx._ra34a3272eStep12()
	__ractx._ra34a3272eIf13()
	__ractx._ra34a3272eStep16()
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eIf2() {
	if __ractx._ra34a3272eCond3() {
		__ractx._ra34a3272eThen4()
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eStep17() {
	__ractx.v8, __ractx.v9 = os.ReadDir(__ractx.v4)
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eCond19() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eThen20() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v9
		panic(_ra34a3272eReturn)
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eIf18() {
	if __ractx._ra34a3272eCond19() {
		__ractx._ra34a3272eThen20()
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eStep21() {
	__ractx.v10 = make([]string, 0, len(__ractx.v8))
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eRangeValue23() {
	__ractx.t14 = __ractx.v8
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eCond26() bool {
	return strings.HasPrefix(__ractx.v11.Name(), ".")
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eThen27() {
	panic(_ra34a3272eLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eIf25() {
	if __ractx._ra34a3272eCond26() {
		__ractx._ra34a3272eThen27()
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eCond29() bool {
	return isLinkMode(__ractx.v11.Type())
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eThen30() {
	panic(_ra34a3272eLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eIf28() {
	if __ractx._ra34a3272eCond29() {
		__ractx._ra34a3272eThen30()
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eStep31() {
	__ractx.v12 = __ractx.v11.Name()
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eCond33() bool {
	return __ractx.v11.IsDir()
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eStep35() {
	__ractx.v12 += "/"
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eThen34() {
	__ractx._ra34a3272eStep35()
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eIf32() {
	if __ractx._ra34a3272eCond33() {
		__ractx._ra34a3272eThen34()
	}
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eCond37() bool {
	return !__ractx.v11.IsDir() && !__ractx.v11.Type().IsRegular()
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eThen38() {
	panic(_ra34a3272eLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra34a3272eCtx) _ra34a3272eIf36() {
	if __ractx._ra34a3272eCond37() {
		__ractx._ra34a3272eThen38()
	}
}
