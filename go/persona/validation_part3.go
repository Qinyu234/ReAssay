package persona

import (
	"fmt"
	"strings"
)

func (__ractx *_ra2603720eCtx) _ra2603720eIf1() {
	if __ractx._ra2603720eCond2() {
		__ractx._ra2603720eThen3()
	}
}
func (__ractx *_ra2603720eCtx) _ra2603720eCond5() bool {
	return strings.TrimSpace(__ractx.v0.Name) == ""
}
func (__ractx *_ra2603720eCtx) _ra2603720eThen6() {
	{
		__ractx.t1 = fmt.Errorf("%w: persona %q is missing a name", ErrInvalid, __ractx.v0.ID)
		panic(_ra2603720eReturn)
	}
}
func (__ractx *_ra2603720eCtx) _ra2603720eIf4() {
	if __ractx._ra2603720eCond5() {
		__ractx._ra2603720eThen6()
	}
}
func (__ractx *_ra2603720eCtx) _ra2603720eCond8() bool {
	return strings.TrimSpace(__ractx.v0.Prompt) == ""
}
func (__ractx *_ra2603720eCtx) _ra2603720eThen9() {
	{
		__ractx.t1 = fmt.Errorf("%w: persona %q is missing a prompt", ErrInvalid, __ractx.v0.ID)
		panic(_ra2603720eReturn)
	}
}
func (__ractx *_ra2603720eCtx) _ra2603720eIf7() {
	if __ractx._ra2603720eCond8() {
		__ractx._ra2603720eThen9()
	}
}
func (__ractx *_ra2603720eCtx) _ra2603720eRangeValue11() {
	__ractx.t4 = __ractx.v0.Skills
}
func (__ractx *_ra2603720eCtx) _ra2603720eCond14() bool {
	return !validID(__ractx.v2.ID)
}
func (__ractx *_ra2603720eCtx) _ra2603720eThen15() {
	{
		__ractx.t1 = fmt.Errorf("%w: persona %q references invalid skill id %q", ErrInvalid, __ractx.v0.ID, __ractx.v2.ID)
		panic(_ra2603720eReturn)
	}
}
func (__ractx *_ra2603720eCtx) _ra2603720eIf13() {
	if __ractx._ra2603720eCond14() {
		__ractx._ra2603720eThen15()
	}
}
func (__ractx *_ra2603720eCtx) _ra2603720eCond17() bool {
	return __ractx.v2.Revision < 0
}
func (__ractx *_ra2603720eCtx) _ra2603720eThen18() {
	{
		__ractx.t1 = fmt.Errorf("%w: skill revision for persona %q must not be negative", ErrInvalid, __ractx.v0.ID)
		panic(_ra2603720eReturn)
	}
}
func (__ractx *_ra2603720eCtx) _ra2603720eIf16() {
	if __ractx._ra2603720eCond17() {
		__ractx._ra2603720eThen18()
	}
}
func (__ractx *_ra2603720eCtx) _ra2603720eLoop12() {
	__ractx._ra2603720eIf13()
	__ractx._ra2603720eIf16()
}
func (__ractx *_ra2603720eCtx) _ra2603720eRange10() {
	__ractx._ra2603720eRangeValue11()
	for _, __ractx.v2 = range __ractx.t4 {
		if _ra2603720eRunLoop(1, func() {
			__ractx._ra2603720eLoop12()
		}) {
			return
		}
	}
}
func (__ractx *_ra2603720eCtx) execute() {
	__ractx._ra2603720eIf1()
	__ractx._ra2603720eIf4()
	__ractx._ra2603720eIf7()
	__ractx._ra2603720eRange10()
	{
		__ractx.t1 = nil
		panic(_ra2603720eReturn)
	}
}

var _ra2603720eReturn = &struct{}{}
