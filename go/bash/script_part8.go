package bash

import "fmt"

func (__ractx *_ra86432df9Ctx) _ra86432df9Case17() bool {
	return __ractx.t24 == RBrace
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody18() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("} without matching {")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case19() bool {
	return __ractx.t24 == Semi
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody20() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("; needs a command before it")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case21() bool {
	return __ractx.t24 == And
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody22() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("&& needs a command before it")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case23() bool {
	return __ractx.t24 == Or
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody24() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("|| needs a command before it")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case25() bool {
	return __ractx.t24 == Pipe
}
func (__ractx *_ra86432df9Ctx) _ra86432df9CaseBody26() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("| needs a command before it")
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9SwitchEnd27() {
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case28() {
	if __ractx._ra86432df9Case25() {
		__ractx._ra86432df9CaseBody26()
		return
	} else {
		__ractx._ra86432df9SwitchEnd27()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case29() {
	if __ractx._ra86432df9Case23() {
		__ractx._ra86432df9CaseBody24()
		return
	} else {
		__ractx._ra86432df9Case28()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case30() {
	if __ractx._ra86432df9Case21() {
		__ractx._ra86432df9CaseBody22()
		return
	} else {
		__ractx._ra86432df9Case29()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case31() {
	if __ractx._ra86432df9Case19() {
		__ractx._ra86432df9CaseBody20()
		return
	} else {
		__ractx._ra86432df9Case30()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case32() {
	if __ractx._ra86432df9Case17() {
		__ractx._ra86432df9CaseBody18()
		return
	} else {
		__ractx._ra86432df9Case31()
	}
}
