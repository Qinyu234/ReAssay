package bash

import osexec "os/exec"

func (__ractx *_ra14adc20aCtx) _ra14adc20aThen79() {
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v23, __ractx.v34.ExitCode(), __ractx.v29, nil
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf77() {
	if __ractx._ra14adc20aCond78() {
		__ractx._ra14adc20aThen79()
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aThen76() {
	{
		__ractx.v34 = *new(*osexec.ExitError)
	}
	__ractx._ra14adc20aIf77()
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v23, 1, __ractx.v29, __ractx.v22
		panic(_ra14adc20aReturn)
	}
}
func (__ractx *_ra14adc20aCtx) _ra14adc20aIf74() {
	if __ractx._ra14adc20aCond75() {
		__ractx._ra14adc20aThen76()
	}
}
func (__ractx *_ra14adc20aCtx) execute() {
	__ractx._ra14adc20aStep1()
	__ractx._ra14adc20aIf2()
	__ractx._ra14adc20aStep5()
	__ractx._ra14adc20aIf6()
	__ractx._ra14adc20aIf9()
	__ractx._ra14adc20aIf12()
	__ractx._ra14adc20aStep16()
	__ractx._ra14adc20aIf17()
	__ractx._ra14adc20aStep20()
	__ractx._ra14adc20aIf21()
	__ractx._ra14adc20aStep24()
	__ractx._ra14adc20aStep25()
	__ractx._ra14adc20aStep26()
	__ractx._ra14adc20aStep27()
	__ractx._ra14adc20aStep28()
	{
		__ractx.v20 = *new(resourceState)
	}
	__ractx._ra14adc20aIf29()
	__ractx._ra14adc20aStep33()
	__ractx._ra14adc20aStep34()
	__ractx._ra14adc20aIf35()
	__ractx._ra14adc20aStep39()
	__ractx._ra14adc20aIf40()
	__ractx._ra14adc20aIf43()
	__ractx._ra14adc20aStep46()
	__ractx._ra14adc20aIf47()
	__ractx._ra14adc20aIf50()
	__ractx._ra14adc20aStep54()
	__ractx._ra14adc20aIf55()
	__ractx._ra14adc20aStep58()
	__ractx._ra14adc20aIf59()
	__ractx._ra14adc20aIf62()
	__ractx._ra14adc20aIf74()
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9 = __ractx.v23, 0, __ractx.v29, nil
		panic(_ra14adc20aReturn)
	}
}

var _ra14adc20aReturn = &struct{}{}

type _ra14adc20aLoop struct {
	id        int
	breakLoop bool
}

func _ra14adc20aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra14adc20aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra14adc20aReturn {
		panic(value)
	}
}
func _ra14adc20aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra14adc20aRecoverLoop(id, recover())
	}()
	fn()
	return
}
