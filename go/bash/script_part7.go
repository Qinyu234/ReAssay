package bash

import "fmt"

type _ra86432df9Ctx struct {
	v0     *parser
	v1     int
	v2     Kind
	v3     *scope
	v4     int
	t5     []Atom
	t6     error
	v7     []Atom
	v8     Op
	v9     Token
	v10    bool
	v11    []Atom
	v12    []Atom
	v13    error
	v14    []Atom
	v15    error
	v16    int
	v17    int
	v18    int
	v19    Atom
	v20    error
	v21    Op
	v22    bool
	defers []func()
	t24    Kind
	t25    Kind
	t26    Kind
	t27    Kind
}

func (__ractx *_ra86432df9Ctx) _ra86432df9Step1() {
	__ractx.v8 = OpStart
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond5() bool {
	return __ractx.v0.index >= len(__ractx.v0.tokens)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond8() bool {
	return __ractx.v2 != 0
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then9() {
	{
		__ractx.t5, __ractx.t6 = nil, unclosedError(__ractx.v2)
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If7() {
	if __ractx._ra86432df9Cond8() {
		__ractx._ra86432df9Then9()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then6() {
	__ractx._ra86432df9If7()
	{
		__ractx.t5, __ractx.t6 = __ractx.v7, nil
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If4() {
	if __ractx._ra86432df9Cond5() {
		__ractx._ra86432df9Then6()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step10() {
	__ractx.v9 = __ractx.v0.tokens[__ractx.v0.index]
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond12() bool {
	return __ractx.v2 != 0 && __ractx.v9.Kind == __ractx.v2
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then13() {
	{
		__ractx.t5, __ractx.t6 = __ractx.v7, nil
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If11() {
	if __ractx._ra86432df9Cond12() {
		__ractx._ra86432df9Then13()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case15() bool {
	return __ractx.t24 == RParen
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody16() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf(") without matching (")
		panic(_ra86432df9Return)
	}
}
