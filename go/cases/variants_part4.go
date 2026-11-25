package cases

import "fmt"

func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eIf1() {
	if __ractx._ra9bea1a3eCond2() {
		__ractx._ra9bea1a3eThen3()
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eCond5() bool {
	return __ractx.v2[__ractx.v1.Name]
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eThen6() {
	{
		__ractx.t3 = fmt.Errorf("%s: duplicate command name %q", __ractx.v0.ID, __ractx.v1.Name)
		panic(_ra9bea1a3eReturn)
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eIf4() {
	if __ractx._ra9bea1a3eCond5() {
		__ractx._ra9bea1a3eThen6()
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eStep7() {
	__ractx.v2[__ractx.v1.Name] = true
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eCond9() bool {
	return len(__ractx.v1.Argv) < 2
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eThen10() {
	{
		__ractx.t3 = fmt.Errorf("%s: command %s needs a program and arguments", __ractx.v0.ID, __ractx.v1.Name)
		panic(_ra9bea1a3eReturn)
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eIf8() {
	if __ractx._ra9bea1a3eCond9() {
		__ractx._ra9bea1a3eThen10()
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eCond12() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eIfInit13() {
	__ractx.v4 = validateArgv(__ractx.v0.ID, __ractx.v1.Name, __ractx.v1.Argv)
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eThen14() {
	{
		__ractx.t3 = __ractx.v4
		panic(_ra9bea1a3eReturn)
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eIf11() {
	__ractx._ra9bea1a3eIfInit13()
	if __ractx._ra9bea1a3eCond12() {
		__ractx._ra9bea1a3eThen14()
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eRangeValue16() {
	__ractx.t7 = __ractx.v1.Env
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eCond19() bool {
	return !identifierRE.MatchString(__ractx.v5)
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eThen20() {
	{
		__ractx.t3 = fmt.Errorf("%s: command %s has invalid environment key %q", __ractx.v0.ID, __ractx.v1.Name, __ractx.v5)
		panic(_ra9bea1a3eReturn)
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eIf18() {
	if __ractx._ra9bea1a3eCond19() {
		__ractx._ra9bea1a3eThen20()
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eLoop17() {
	__ractx._ra9bea1a3eIf18()
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eRange15() {
	__ractx._ra9bea1a3eRangeValue16()
	for __ractx.v5 = range __ractx.t7 {
		if _ra9bea1a3eRunLoop(1, func() {
			__ractx._ra9bea1a3eLoop17()
		}) {
			return
		}
	}
}
func (__ractx *_ra9bea1a3eCtx) _ra9bea1a3eCond22() bool {
	return __ractx.v1.Optional && __ractx.v1.Argv[0] != "tsc"
}
