package bash

import "strings"

func Toolchain(name string) bool {
	return toolchainPrograms[name]
}
func isAssignment(word string) (result1 bool) {
	__ractx := &_ra9f65b7eCtx{v0: word}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra9f65b7eRecoverReturn(value)
	}()
	defer func() {
		_ra9f65b7eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra9f65b7eCtx struct {
	v0     string
	t1     bool
	v2     string
	v3     bool
	v4     int
	v5     rune
	v6     bool
	defers []func()
	t8     string
}

func (__ractx *_ra9f65b7eCtx) _ra9f65b7eStep1() {
	__ractx.v2, _, __ractx.v3 = strings.Cut(__ractx.v0, "=")
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eCond3() bool {
	return !__ractx.v3 || __ractx.v2 == ""
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eThen4() {
	{
		__ractx.t1 = false
		panic(_ra9f65b7eReturn)
	}
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eIf2() {
	if __ractx._ra9f65b7eCond3() {
		__ractx._ra9f65b7eThen4()
	}
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eRangeValue6() {
	__ractx.t8 = __ractx.v2
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eStep8() {
	__ractx.v6 = _raAny(func() bool {
		return __ractx.v5 >= 'a' && __ractx.v5 <= 'z'
	}, func() bool {
		return __ractx.v5 >= 'A' && __ractx.v5 <= 'Z'
	}, func() bool {
		return __ractx.v5 == '_'
	})
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eCond10() bool {
	return __ractx.v4 == 0 && !__ractx.v6
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eThen11() {
	{
		__ractx.t1 = false
		panic(_ra9f65b7eReturn)
	}
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eIf9() {
	if __ractx._ra9f65b7eCond10() {
		__ractx._ra9f65b7eThen11()
	}
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eCond13() bool {
	return !__ractx.v6 && !(__ractx.v5 >= '0' && __ractx.v5 <= '9')
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eThen14() {
	{
		__ractx.t1 = false
		panic(_ra9f65b7eReturn)
	}
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eIf12() {
	if __ractx._ra9f65b7eCond13() {
		__ractx._ra9f65b7eThen14()
	}
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eLoop7() {
	__ractx._ra9f65b7eStep8()
	__ractx._ra9f65b7eIf9()
	__ractx._ra9f65b7eIf12()
}
func (__ractx *_ra9f65b7eCtx) _ra9f65b7eRange5() {
	__ractx._ra9f65b7eRangeValue6()
	for __ractx.v4, __ractx.v5 = range __ractx.t8 {
		if _ra9f65b7eRunLoop(1, func() {
			__ractx._ra9f65b7eLoop7()
		}) {
			return
		}
	}
}
