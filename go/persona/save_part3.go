package persona

import (
	"fmt"
	"os"
)

func (__ractx *_ra75d5f01Ctx) _ra75d5f01Cond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Then4() {
	{
		__ractx.t2 = fmt.Errorf("persona: failed to create temporary file: %w", __ractx.v4)
		panic(_ra75d5f01Return)
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01If2() {
	if __ractx._ra75d5f01Cond3() {
		__ractx._ra75d5f01Then4()
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Step5() {
	__ractx.v5 = __ractx.v3.Name()
	__ractx.v6 = func() {
		__ractx.v3.Close()
		os.Remove(__ractx.v5)
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Cond7() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01IfInit8() {
	__ractx.v7 = __ractx.v3.Chmod(0o600)
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Step10() {
	__ractx.v6()
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Then9() {
	__ractx._ra75d5f01Step10()
	{
		__ractx.t2 = fmt.Errorf("persona: failed to set temporary file permissions: %w", __ractx.v7)
		panic(_ra75d5f01Return)
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01If6() {
	__ractx._ra75d5f01IfInit8()
	if __ractx._ra75d5f01Cond7() {
		__ractx._ra75d5f01Then9()
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Cond12() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01IfInit13() {
	_, __ractx.v8 = __ractx.v3.Write(__ractx.v1)
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Step15() {
	__ractx.v6()
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Then14() {
	__ractx._ra75d5f01Step15()
	{
		__ractx.t2 = fmt.Errorf("persona: failed to write temporary file: %w", __ractx.v8)
		panic(_ra75d5f01Return)
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01If11() {
	__ractx._ra75d5f01IfInit13()
	if __ractx._ra75d5f01Cond12() {
		__ractx._ra75d5f01Then14()
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Cond17() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01IfInit18() {
	__ractx.v9 = __ractx.v3.Sync()
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Step20() {
	__ractx.v6()
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01Then19() {
	__ractx._ra75d5f01Step20()
	{
		__ractx.t2 = fmt.Errorf("persona: failed to sync temporary file: %w", __ractx.v9)
		panic(_ra75d5f01Return)
	}
}
func (__ractx *_ra75d5f01Ctx) _ra75d5f01If16() {
	__ractx._ra75d5f01IfInit18()
	if __ractx._ra75d5f01Cond17() {
		__ractx._ra75d5f01Then19()
	}
}
