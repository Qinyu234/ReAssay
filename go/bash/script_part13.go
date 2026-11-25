package bash

import "fmt"

func (__ractx *_ra86432df9Ctx) _ra86432df9Then106() {
	{
		__ractx.t5, __ractx.t6 = __ractx.v7, nil
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If104() {
	if __ractx._ra86432df9Cond105() {
		__ractx._ra86432df9Then106()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step107() {
	__ractx.v21, __ractx.v22 = operatorOf(__ractx.v9.Kind)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond109() bool {
	return !__ractx.v22
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case112() bool {
	return __ractx.t27 == Pipe
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody113() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("a group cannot be a pipe stage; put the pipe inside the group")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case114() bool {
	return __ractx.t27 == RParen
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody115() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf(") without matching (")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case116() bool {
	return __ractx.t27 == RBrace
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody117() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("} without matching {")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9SwitchEnd118() {
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case119() {
	if __ractx._ra86432df9Case116() {
		__ractx._ra86432df9CaseBody117()
		return
	} else {
		__ractx._ra86432df9SwitchEnd118()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case120() {
	if __ractx._ra86432df9Case114() {
		__ractx._ra86432df9CaseBody115()
		return
	} else {
		__ractx._ra86432df9Case119()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case121() {
	if __ractx._ra86432df9Case112() {
		__ractx._ra86432df9CaseBody113()
		return
	} else {
		__ractx._ra86432df9Case120()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Switch111() {
	__ractx.t27 = __ractx.v9.Kind
	__ractx._ra86432df9Case121()
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then110() {
	__ractx._ra86432df9Switch111()
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("%s is not a command separator", tokenName(__ractx.v9.Kind))
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If108() {
	if __ractx._ra86432df9Cond109() {
		__ractx._ra86432df9Then110()
	}
}
