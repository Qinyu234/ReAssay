package bash

import "reassay/world"

func (__ractx *_raa820e406Ctx) _raa820e406Case28() {
	if __ractx._raa820e406Case10() {
		__ractx._raa820e406CaseBody11()
		return
	} else {
		__ractx._raa820e406Case27()
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Case29() {
	if __ractx._raa820e406Case8() {
		__ractx._raa820e406CaseBody9()
		return
	} else {
		__ractx._raa820e406Case28()
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Switch7() {
	__ractx.t4 = __ractx.v0.Step.kind
	__ractx._raa820e406Case29()
}
func (__ractx *_raa820e406Ctx) _raa820e406Cond31() bool {
	return __ractx.v0.Step.redirect == ""
}
func (__ractx *_raa820e406Ctx) _raa820e406Then32() {
	{
		__ractx.t1 = nil
		panic(_raa820e406Return)
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406If30() {
	if __ractx._raa820e406Cond31() {
		__ractx._raa820e406Then32()
	}
}
func (__ractx *_raa820e406Ctx) _raa820e406Step33() {
	__ractx.v2 = world.KindRedirect
}
func (__ractx *_raa820e406Ctx) _raa820e406Cond35() bool {
	return __ractx.v0.Step.appendTo
}
func (__ractx *_raa820e406Ctx) _raa820e406Step37() {
	__ractx.v2 = world.KindRedirectAppend
}
func (__ractx *_raa820e406Ctx) _raa820e406Then36() {
	__ractx._raa820e406Step37()
}
func (__ractx *_raa820e406Ctx) _raa820e406If34() {
	if __ractx._raa820e406Cond35() {
		__ractx._raa820e406Then36()
	}
}
func (__ractx *_raa820e406Ctx) execute() {
	__ractx._raa820e406If1()
	__ractx._raa820e406If4()
	__ractx._raa820e406Switch7()
	__ractx._raa820e406If30()
	__ractx._raa820e406Step33()
	__ractx._raa820e406If34()
	{
		__ractx.t1 = []world.Op{{Kind: __ractx.v2, Path: __ractx.v0.Step.redirect}}
		panic(_raa820e406Return)
	}
}

var _raa820e406Return = &struct{}{}

type _raa820e406Loop struct {
	id        int
	breakLoop bool
}

func _raa820e406RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa820e406RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa820e406Return {
		panic(value)
	}
}
func _raa820e406RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa820e406RecoverLoop(id, recover())
	}()
	fn()
	return
}
