package bash

import "strings"

func (__ractx *_ra5b25dafCtx) _ra5b25dafRange33() {
	__ractx._ra5b25dafRangeValue34()
	for _, __ractx.v12 = range __ractx.t21 {
		if _ra5b25dafRunLoop(2, func() {
			__ractx._ra5b25dafLoop35()
		}) {
			return
		}
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep42() {
	__ractx.v11()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCaseBody29() {
	{
		__ractx.v8 = *new([]string)
	}
	__ractx._ra5b25dafStep30()
	__ractx._ra5b25dafStep31()
	__ractx._ra5b25dafStep32()
	__ractx._ra5b25dafRange33()
	__ractx._ra5b25dafStep42()
	{
		__ractx.t2, __ractx.t3 = joinLines(__ractx.v8), nil
		panic(_ra5b25dafReturn)
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCase43() bool {
	return __ractx.t19 == "cut"
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafRangeValue46() {
	__ractx.t22 = __ractx.v4
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep48() {
	__ractx.v15 = strings.Split(__ractx.v14, __ractx.v1.delim)
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafRangeValue50() {
	__ractx.t23 = __ractx.v1.fields
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafCond53() bool {
	return __ractx.v17-1 < len(__ractx.v15)
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep55() {
	__ractx.v16 = append(__ractx.v16, __ractx.v15[__ractx.v17-1])
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafThen54() {
	__ractx._ra5b25dafStep55()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafIf52() {
	if __ractx._ra5b25dafCond53() {
		__ractx._ra5b25dafThen54()
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafLoop51() {
	__ractx._ra5b25dafIf52()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafRange49() {
	__ractx._ra5b25dafRangeValue50()
	for _, __ractx.v17 = range __ractx.t23 {
		if _ra5b25dafRunLoop(4, func() {
			__ractx._ra5b25dafLoop51()
		}) {
			return
		}
	}
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafStep56() {
	__ractx.v13 = append(__ractx.v13, strings.Join(__ractx.v16, __ractx.v1.delim))
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafLoop47() {
	__ractx._ra5b25dafStep48()
	{
		__ractx.v16 = *new([]string)
	}
	__ractx._ra5b25dafRange49()
	__ractx._ra5b25dafStep56()
}
func (__ractx *_ra5b25dafCtx) _ra5b25dafRange45() {
	__ractx._ra5b25dafRangeValue46()
	for _, __ractx.v14 = range __ractx.t22 {
		if _ra5b25dafRunLoop(3, func() {
			__ractx._ra5b25dafLoop47()
		}) {
			return
		}
	}
}
