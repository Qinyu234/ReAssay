package world

import "os"

func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8If30() {
	__ractx._ra5df41ef8IfInit32()
	if __ractx._ra5df41ef8Cond31() {
		__ractx._ra5df41ef8Then33()
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Cond35() bool {
	return __ractx.v17 != nil
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8IfInit36() {
	__ractx.v17 = os.Rename(__ractx.v14, __ractx.v5)
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Cond39() bool {
	return __ractx.v18 == nil
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8IfInit40() {
	_, __ractx.v18 = os.Stat(__ractx.v5)
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Then41() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, nil
		panic(_ra5df41ef8Return)
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8If38() {
	__ractx._ra5df41ef8IfInit40()
	if __ractx._ra5df41ef8Cond39() {
		__ractx._ra5df41ef8Then41()
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8Then37() {
	__ractx._ra5df41ef8If38()
	{
		__ractx.t2, __ractx.t3 = "", __ractx.v17
		panic(_ra5df41ef8Return)
	}
}
func (__ractx *_ra5df41ef8Ctx) _ra5df41ef8If34() {
	__ractx._ra5df41ef8IfInit36()
	if __ractx._ra5df41ef8Cond35() {
		__ractx._ra5df41ef8Then37()
	}
}
func (__ractx *_ra5df41ef8Ctx) execute() {
	__ractx._ra5df41ef8Step1()
	__ractx._ra5df41ef8If2()
	__ractx._ra5df41ef8Step6()
	__ractx._ra5df41ef8If7()
	__ractx._ra5df41ef8Step10()
	__ractx._ra5df41ef8If11()
	__ractx._ra5df41ef8Step15()
	__ractx._ra5df41ef8If16()
	__ractx._ra5df41ef8Step20()
	__ractx._ra5df41ef8If21()
	__ractx._ra5df41ef8Step24()
	{
		deferFn := os.Remove
		var deferArg0 string = __ractx.v14
		__ractx.defers = append(__ractx.defers, func() {
			deferFn(deferArg0)
		})
	}
	__ractx._ra5df41ef8If25()
	__ractx._ra5df41ef8If30()
	__ractx._ra5df41ef8If34()
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, nil
		panic(_ra5df41ef8Return)
	}
}

var _ra5df41ef8Return = &struct{}{}

type _ra5df41ef8Loop struct {
	id        int
	breakLoop bool
}

func _ra5df41ef8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5df41ef8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5df41ef8Return {
		panic(value)
	}
}
