package auth

import (
	"fmt"
	"strings"
	"unicode"
)

func (__ractx *_ra3a226d17Ctx) _ra3a226d17If13() {
	if __ractx._ra3a226d17Cond14() {
		__ractx._ra3a226d17Then15()
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Cond17() bool {
	return strings.IndexFunc(__ractx.v0, unicode.IsControl) >= 0
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Then18() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("contains a control character")
		panic(_ra3a226d17Return)
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17If16() {
	if __ractx._ra3a226d17Cond17() {
		__ractx._ra3a226d17Then18()
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Step19() {
	__ractx.v3 = strings.Split(__ractx.v0, "/")
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17RangeValue21() {
	__ractx.t6 = __ractx.v3
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Case24() bool {
	return __ractx.t7 == ""
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17CaseBody25() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("contains an empty path segment")
		panic(_ra3a226d17Return)
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Case26() bool {
	return __ractx.t7 == "."
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17CaseBody27() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("contains a . path segment")
		panic(_ra3a226d17Return)
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Case28() bool {
	return __ractx.t7 == ".."
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17CaseBody29() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("contains a .. path segment")
		panic(_ra3a226d17Return)
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17SwitchEnd30() {
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Case31() {
	if __ractx._ra3a226d17Case28() {
		__ractx._ra3a226d17CaseBody29()
		return
	} else {
		__ractx._ra3a226d17SwitchEnd30()
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Case32() {
	if __ractx._ra3a226d17Case26() {
		__ractx._ra3a226d17CaseBody27()
		return
	} else {
		__ractx._ra3a226d17Case31()
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Case33() {
	if __ractx._ra3a226d17Case24() {
		__ractx._ra3a226d17CaseBody25()
		return
	} else {
		__ractx._ra3a226d17Case32()
	}
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Switch23() {
	__ractx.t7 = __ractx.v4
	__ractx._ra3a226d17Case33()
}
func (__ractx *_ra3a226d17Ctx) _ra3a226d17Loop22() {
	__ractx._ra3a226d17Switch23()
}
