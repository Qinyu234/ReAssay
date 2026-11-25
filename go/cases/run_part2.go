package cases

import (
	"context"
	"fmt"
	"time"
)

func (__ractx *_ra3f451250Ctx) _ra3f451250If10() {
	__ractx._ra3f451250IfInit12()
	if __ractx._ra3f451250Cond11() {
		__ractx._ra3f451250Then13()
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Cond15() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Step17() {
	fmt.Fprintf(__ractx.v2, "%s (%s): %s\n", __ractx.v5.ID, __ractx.v5.Lang, __ractx.v5.Title)
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Then16() {
	__ractx._ra3f451250Step17()
}
func (__ractx *_ra3f451250Ctx) _ra3f451250If14() {
	if __ractx._ra3f451250Cond15() {
		__ractx._ra3f451250Then16()
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Step18() {
	__ractx.v12, __ractx.v13 = context.WithTimeout(__ractx.v0, __ractx.v5.Timeout())
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Step19() {
	__ractx.v14, __ractx.v15 = selectVariant(__ractx.v12, __ractx.v5)
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Cond21() bool {
	return __ractx.v15 != ""
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Step23() {
	__ractx.v8.Status = "skipped"
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Then22() {
	__ractx._ra3f451250Step23()
	{
		__ractx.t3, __ractx.t4 = __ractx.v9(fmt.Errorf("%w: %s: %s", ErrSkipped, __ractx.v5.ID, __ractx.v15))
		panic(_ra3f451250Return)
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250If20() {
	if __ractx._ra3f451250Cond21() {
		__ractx._ra3f451250Then22()
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Step24() {
	__ractx.v8.Variant = __ractx.v14.Name
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Cond26() bool {
	return __ractx.v16 != nil
}
func (__ractx *_ra3f451250Ctx) _ra3f451250IfInit27() {
	__ractx.v16 = runCommands(runCommandsArgs{ctx: __ractx.v12,
		dir: __ractx.v10, plan: __ractx.v5, variant: __ractx.v14, out: __ractx.v2, report: &__ractx.v8})
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Then28() {
	{
		__ractx.t3, __ractx.t4 = __ractx.v9(__ractx.v16)
		panic(_ra3f451250Return)
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250If25() {
	__ractx._ra3f451250IfInit27()
	if __ractx._ra3f451250Cond26() {
		__ractx._ra3f451250Then28()
	}
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Step29() {
	__ractx.v8.Status = "passed"
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Cond31() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Step33() {
	fmt.Fprintf(__ractx.v2, "  passed in %s\n", __ractx.v8.Elapsed.Round(time.Millisecond))
}
func (__ractx *_ra3f451250Ctx) _ra3f451250Then32() {
	__ractx._ra3f451250Step33()
}
func (__ractx *_ra3f451250Ctx) _ra3f451250If30() {
	if __ractx._ra3f451250Cond31() {
		__ractx._ra3f451250Then32()
	}
}
