package bash

import "fmt"

func (__ractx *_ra86432df9Ctx) _ra86432df9Step72() {
	__ractx.v18 = len(__ractx.v0.runes)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond74() bool {
	return __ractx.v17 < len(__ractx.v0.tokens)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step76() {
	__ractx.v18 = __ractx.v0.tokens[__ractx.v17].Pos
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case78() bool {
	return __ractx.t26 == LParen
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody79() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("( must start a command: put it after ;, &&, || or at the start")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case80() bool {
	return __ractx.t26 == LBrace
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody81() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("{ must start a command: put it after ;, &&, || or at the start")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9SwitchEnd82() {
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case83() {
	if __ractx._ra86432df9Case80() {
		__ractx._ra86432df9CaseBody81()
		return
	} else {
		__ractx._ra86432df9SwitchEnd82()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case84() {
	if __ractx._ra86432df9Case78() {
		__ractx._ra86432df9CaseBody79()
		return
	} else {
		__ractx._ra86432df9Case83()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Switch77() {
	__ractx.t26 = __ractx.v0.tokens[__ractx.v17].Kind
	__ractx._ra86432df9Case84()
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then75() {
	__ractx._ra86432df9Step76()
	__ractx._ra86432df9Switch77()
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If73() {
	if __ractx._ra86432df9Cond74() {
		__ractx._ra86432df9Then75()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step85() {
	__ractx.v19, __ractx.v20 = newAtom(__ractx.v0.line,
		segmentText(__ractx.v0.runes, __ractx.v4, __ractx.v18), __ractx.v8, __ractx.v0.tokens[__ractx.v16:__ractx.v17])
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond87() bool {
	return __ractx.v20 != nil
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then88() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v20
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If86() {
	if __ractx._ra86432df9Cond87() {
		__ractx._ra86432df9Then88()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step89() {
	__ractx.v19.scope = __ractx.v3
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step90() {
	__ractx.v19.state = __ractx.v0.state
}
