package bash

func (__ractx *_ra86432df9Ctx) _ra86432df9Step91() {
	__ractx.v19.negate = __ractx.v10
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step92() {
	__ractx.v11 = []Atom{__ractx.v19}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9SwitchDefault65() {
	__ractx._ra86432df9Step66()
	__ractx._ra86432df9For67()
	__ractx._ra86432df9Step71()
	__ractx._ra86432df9Step72()
	__ractx._ra86432df9If73()
	__ractx._ra86432df9Step85()
	__ractx._ra86432df9If86()
	__ractx._ra86432df9Step89()
	__ractx._ra86432df9Step90()
	__ractx._ra86432df9Step91()
	__ractx._ra86432df9Step92()
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case93() {
	if __ractx._ra86432df9Case63() {
		__ractx._ra86432df9CaseBody64()
		return
	} else {
		__ractx._ra86432df9SwitchDefault65()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case94() {
	if __ractx._ra86432df9Case56() {
		__ractx._ra86432df9CaseBody57()
		return
	} else {
		__ractx._ra86432df9Case93()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Case95() {
	if __ractx._ra86432df9Case49() {
		__ractx._ra86432df9CaseBody50()
		return
	} else {
		__ractx._ra86432df9Case94()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Switch48() {
	__ractx.t25 = __ractx.v9.Kind
	__ractx._ra86432df9Case95()
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step96() {
	__ractx.v7 = append(__ractx.v7, __ractx.v11...)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond98() bool {
	return __ractx.v0.index >= len(__ractx.v0.tokens)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond101() bool {
	return __ractx.v2 != 0
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then102() {
	{
		__ractx.t5, __ractx.t6 = nil, unclosedError(__ractx.v2)
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If100() {
	if __ractx._ra86432df9Cond101() {
		__ractx._ra86432df9Then102()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then99() {
	__ractx._ra86432df9If100()
	{
		__ractx.t5, __ractx.t6 = __ractx.v7, nil
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If97() {
	if __ractx._ra86432df9Cond98() {
		__ractx._ra86432df9Then99()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step103() {
	__ractx.v9 = __ractx.v0.tokens[__ractx.v0.index]
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond105() bool {
	return __ractx.v2 != 0 && __ractx.v9.Kind == __ractx.v2
}
