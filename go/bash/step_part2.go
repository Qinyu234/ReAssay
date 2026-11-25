package bash

import "errors"

type _ra51b28c16Ctx struct {
	v0     []Token
	t1     *step
	t2     error
	v3     []Token
	v4     string
	v5     bool
	v6     bool
	v7     error
	v8     *step
	defers []func()
}

func (__ractx *_ra51b28c16Ctx) _ra51b28c16Step1() {
	__ractx.v3, __ractx.v4, __ractx.v5, __ractx.v6, __ractx.v7 = splitRedirect(__ractx.v0)
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Cond3() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v7
		panic(_ra51b28c16Return)
	}
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16If2() {
	if __ractx._ra51b28c16Cond3() {
		__ractx._ra51b28c16Then4()
	}
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Cond6() bool {
	return hasPipe(__ractx.v3)
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Step8() {
	__ractx.v8, __ractx.v7 = parsePipeline(__ractx.v3)
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Then7() {
	__ractx._ra51b28c16Step8()
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16If5() {
	if __ractx._ra51b28c16Cond6() {
		__ractx._ra51b28c16Then7()
		return
	} else {
		__ractx._ra51b28c16Else9()
	}
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Step10() {
	__ractx.v8, __ractx.v7 = parseAction(__ractx.v3)
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Else9() {
	__ractx._ra51b28c16Step10()
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Cond12() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Then13() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v7
		panic(_ra51b28c16Return)
	}
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16If11() {
	if __ractx._ra51b28c16Cond12() {
		__ractx._ra51b28c16Then13()
	}
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Cond15() bool {
	return !__ractx.v6
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Then16() {
	{
		__ractx.t1, __ractx.t2 = __ractx.v8, nil
		panic(_ra51b28c16Return)
	}
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16If14() {
	if __ractx._ra51b28c16Cond15() {
		__ractx._ra51b28c16Then16()
	}
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Cond18() bool {
	return !redirectable(__ractx.v8.kind)
}
func (__ractx *_ra51b28c16Ctx) _ra51b28c16Then19() {
	{
		__ractx.t1, __ractx.t2 = nil, errors.New("redirect needs a stdout command")
		panic(_ra51b28c16Return)
	}
}
