package bash

import "strings"

func _ra1e098199Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func parseSubstitution(rest string) (result1 sedOp, result2 error) {
	__ractx := &_ra32b20044Ctx{v0: rest}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra32b20044RecoverReturn(value)
	}()
	defer func() {
		_ra32b20044RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra32b20044Ctx struct {
	v0     string
	t1     sedOp
	t2     error
	v3     string
	v4     int
	v5     []string
	v6     string
	defers []func()
}

func (__ractx *_ra32b20044Ctx) _ra32b20044Cond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_ra32b20044Ctx) _ra32b20044Then3() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedSep
		panic(_ra32b20044Return)
	}
}
func (__ractx *_ra32b20044Ctx) _ra32b20044If1() {
	if __ractx._ra32b20044Cond2() {
		__ractx._ra32b20044Then3()
	}
}
func (__ractx *_ra32b20044Ctx) _ra32b20044Step4() {
	__ractx.v3, __ractx.v4 = firstRune(__ractx.v0)
}
func (__ractx *_ra32b20044Ctx) _ra32b20044Step5() {
	__ractx.v5 = strings.Split(__ractx.v0[__ractx.v4:], __ractx.v3)
}
func (__ractx *_ra32b20044Ctx) _ra32b20044Cond7() bool {
	return len(__ractx.v5) < 2
}
func (__ractx *_ra32b20044Ctx) _ra32b20044Then8() {
	{
		__ractx.t1, __ractx.t2 = sedOp{}, errSedParts
		panic(_ra32b20044Return)
	}
}
func (__ractx *_ra32b20044Ctx) _ra32b20044If6() {
	if __ractx._ra32b20044Cond7() {
		__ractx._ra32b20044Then8()
	}
}
func (__ractx *_ra32b20044Ctx) _ra32b20044Step9() {
	__ractx.v6 = ""
}
func (__ractx *_ra32b20044Ctx) _ra32b20044Cond11() bool {
	return len(__ractx.v5) > 2
}
func (__ractx *_ra32b20044Ctx) _ra32b20044Step13() {
	__ractx.v6 = __ractx.v5[2]
}
func (__ractx *_ra32b20044Ctx) _ra32b20044Then12() {
	__ractx._ra32b20044Step13()
}
func (__ractx *_ra32b20044Ctx) _ra32b20044If10() {
	if __ractx._ra32b20044Cond11() {
		__ractx._ra32b20044Then12()
	}
}
func (__ractx *_ra32b20044Ctx) _ra32b20044Cond15() bool {
	return __ractx.v6 != "" && __ractx.v6 != "g"
}
