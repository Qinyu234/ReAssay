package bash

import "fmt"

func (__ractx *_ra86432df9Ctx) _ra86432df9Step122() {
	__ractx.v0.index++
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond124() bool {
	return __ractx.v0.index >= len(__ractx.v0.tokens)
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond127() bool {
	return __ractx.v2 != 0
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then128() {
	{
		__ractx.t5, __ractx.t6 = __ractx.v7, nil
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If126() {
	if __ractx._ra86432df9Cond127() {
		__ractx._ra86432df9Then128()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then125() {
	__ractx._ra86432df9If126()
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("%s needs a command after it", __ractx.v21)
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If123() {
	if __ractx._ra86432df9Cond124() {
		__ractx._ra86432df9Then125()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond130() bool {
	return __ractx.v2 != 0 && __ractx.v0.tokens[__ractx.v0.index].Kind == __ractx.v2
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Cond133() bool {
	return __ractx.v9.Kind != Semi
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then134() {
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("%s needs a command after it", __ractx.v21)
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If132() {
	if __ractx._ra86432df9Cond133() {
		__ractx._ra86432df9Then134()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Then131() {
	__ractx._ra86432df9If132()
	{
		__ractx.t5, __ractx.t6 = __ractx.v7, nil
		panic(_ra86432df9Return)
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9If129() {
	if __ractx._ra86432df9Cond130() {
		__ractx._ra86432df9Then131()
	}
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step135() {
	__ractx.v8 = __ractx.v21
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Step136() {
	__ractx.v4 = __ractx.v9.Pos + len([]rune(__ractx.v21.String()))
}
func (__ractx *_ra86432df9Ctx) _ra86432df9Loop3() {
	__ractx._ra86432df9If4()
	__ractx._ra86432df9Step10()
	__ractx._ra86432df9If11()
	__ractx._ra86432df9Switch14()
	__ractx._ra86432df9Step34()
	__ractx._ra86432df9If35()
	{
		__ractx.v11 = *new([]Atom)
	}
	__ractx._ra86432df9Switch48()
	__ractx._ra86432df9Step96()
	__ractx._ra86432df9If97()
	__ractx._ra86432df9Step103()
	__ractx._ra86432df9If104()
	__ractx._ra86432df9Step107()
	__ractx._ra86432df9If108()
	__ractx._ra86432df9Step122()
	__ractx._ra86432df9If123()
	__ractx._ra86432df9If129()
	__ractx._ra86432df9Step135()
	__ractx._ra86432df9Step136()
}
