package bash

import "fmt"

func (__ractx *_ra86432df9Ctx) _ra86432df9Then54() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v13
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If52() {
	if __ractx._ra86432df9Cond53() {
		__ractx._ra86432df9Then54()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step55() {
	__ractx.v11 = __ractx.v12
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody50() {
	__ractx._ra86432df9Step51()
	__ractx._ra86432df9If52()
	__ractx._ra86432df9Step55()
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case56() bool {
	return __ractx.t25 == LBrace
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step58() {
	__ractx.v14, __ractx.v15 = __ractx.v0.parseGroup(__ractx.v1, __ractx.v8, __ractx.v10, __ractx.v3, RBrace)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond60() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then61() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v15
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If59() {
	if __ractx._ra86432df9Cond60() {
		__ractx._ra86432df9Then61()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step62() {
	__ractx.v11 = __ractx.v14
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody57() {
	__ractx._ra86432df9Step58()
	__ractx._ra86432df9If59()
	__ractx._ra86432df9Step62()
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case63() bool {
	return _ra86432df9Any(func() bool {
		return __ractx.t25 == Redirect
	}, func() bool {
		return __ractx.t25 == RedirectAppend
	})
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody64() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("redirect needs a stdout command")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step66() {
	__ractx.v16 = __ractx.v0.index
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond68() bool {
	return __ractx.v0.index < len(__ractx.v0.tokens) && !breaksSegment(__ractx.v0.tokens[__ractx.v0.index].Kind)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step70() {
	__ractx.v0.index++
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Loop69() {
	__ractx._ra86432df9Step70()
}
func (__ractx *_ra86432df9Ctx) _ra86432df9For67() {
	for __ractx._ra86432df9Cond68() {
		if _ra86432df9RunLoop(2, func() {
			__ractx._ra86432df9Loop69()
		}) {
			return
		}
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step71() {
	__ractx.v17 = __ractx.v0.index
}
