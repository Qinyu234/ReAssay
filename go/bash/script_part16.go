package bash

import "fmt"

type _ra19f67c28Ctx struct {
	v0     *parser
	v1     int
	v2     Op
	v3     bool
	v4     *scope
	v5     Kind
	t6     []Atom
	t7     error
	v8     Token
	v9     *scope
	v10    []Atom
	v11    error
	v12    Atom
	defers []func()
}

func (__ractx *_ra19f67c28Ctx) _ra19f67c28Cond2() bool {
	return __ractx.v1 >= maxNesting
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Then3() {
	{
		__ractx.t6, __ractx.t7 = nil, fmt.Errorf("nesting depth exceeds %d levels", maxNesting)
		panic(_ra19f67c28Return)
	}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28If1() {
	if __ractx._ra19f67c28Cond2() {
		__ractx._ra19f67c28Then3()
	}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Step4() {
	__ractx.v8 = __ractx.v0.tokens[__ractx.v0.index]
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Step5() {
	__ractx.v0.index++
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Step6() {
	__ractx.v9 = &scope{parent: __ractx.v4, negate: __ractx.v3, subshell: __ractx.v8.Kind == LParen}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Step7() {
	__ractx.v10, __ractx.v11 = __ractx.v0.parseList(__ractx.v1+1, __ractx.v5, __ractx.v9, __ractx.v8.Pos+1)
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Cond9() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Then10() {
	{
		__ractx.t6, __ractx.t7 = nil, __ractx.v11
		panic(_ra19f67c28Return)
	}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28If8() {
	if __ractx._ra19f67c28Cond9() {
		__ractx._ra19f67c28Then10()
	}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Cond12() bool {
	return __ractx.v0.index >= len(__ractx.v0.tokens) || __ractx.v0.tokens[__ractx.v0.index].Kind != __ractx.v5
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Then13() {
	{
		__ractx.t6, __ractx.t7 = nil, unclosedError(__ractx.v5)
		panic(_ra19f67c28Return)
	}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28If11() {
	if __ractx._ra19f67c28Cond12() {
		__ractx._ra19f67c28Then13()
	}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Cond15() bool {
	return len(__ractx.v10) == 0
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Then16() {
	{
		__ractx.t6, __ractx.t7 = nil, fmt.Errorf("%s needs at least one command", groupName(__ractx.v5))
		panic(_ra19f67c28Return)
	}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28If14() {
	if __ractx._ra19f67c28Cond15() {
		__ractx._ra19f67c28Then16()
	}
}
func (__ractx *_ra19f67c28Ctx) _ra19f67c28Cond18() bool {
	return __ractx.v5 == RBrace && (__ractx.v0.index == 0 || __ractx.v0.tokens[__ractx.v0.index-1].Kind != Semi)
}
