package bash

import "fmt"

func (__ractx *_ra86432df9Ctx) _ra86432df9Case33() {
	if __ractx._ra86432df9Case15() {
		__ractx._ra86432df9CaseBody16()
		return
	} else {
		__ractx._ra86432df9Case32()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Switch14() {
	__ractx.t24 = __ractx.v9.Kind
	__ractx._ra86432df9Case33()
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step34() {
	__ractx.v10 = false
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond36() bool {
	return __ractx.v9.Kind == Bang
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step38() {
	__ractx.v10 = true
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step39() {
	__ractx.v4 = __ractx.v9.Pos
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step40() {
	__ractx.v0.index++
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond42() bool {
	return __ractx.v0.index >= len(__ractx.v0.tokens)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then43() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("! needs a command after it")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If41() {
	if __ractx._ra86432df9Cond42() {
		__ractx._ra86432df9Then43()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond45() bool {
	return __ractx.v0.tokens[__ractx.v0.index].Kind == Bang
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then46() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("!! is not supported; ! takes exactly one command")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If44() {
	if __ractx._ra86432df9Cond45() {
		__ractx._ra86432df9Then46()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step47() {
	__ractx.v9 = __ractx.v0.tokens[__ractx.v0.index]
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then37() {
	__ractx._ra86432df9Step38()
	__ractx._ra86432df9Step39()
	__ractx._ra86432df9Step40()
	__ractx._ra86432df9If41()
	__ractx._ra86432df9If44()
	__ractx._ra86432df9Step47()
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If35() {
	if __ractx._ra86432df9Cond36() {
		__ractx._ra86432df9Then37()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case49() bool {
	return __ractx.t25 == LParen
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step51() {
	__ractx.v12, __ractx.v13 = __ractx.v0.parseGroup(__ractx.v1, __ractx.v8, __ractx.v10, __ractx.v3, RParen)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond53() bool {
	return __ractx.v13 != nil
}
