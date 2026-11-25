package persona

import "fmt"

func (__ractx *_ra9d238b95Ctx) _ra9d238b95Cond16() bool {
	return __ractx.v5.Version > storageVersion
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Then17() {
	{
		__ractx.t1 = fmt.Errorf("%w: unknown catalog version %d", ErrInvalid, __ractx.v5.Version)
		panic(_ra9d238b95Return)
	}
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95If15() {
	if __ractx._ra9d238b95Cond16() {
		__ractx._ra9d238b95Then17()
	}
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Cond19() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95IfInit20() {
	__ractx.v7 = __ractx.v4.load(__ractx.v5)
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Then21() {
	{
		__ractx.t1 = __ractx.v7
		panic(_ra9d238b95Return)
	}
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95If18() {
	__ractx._ra9d238b95IfInit20()
	if __ractx._ra9d238b95Cond19() {
		__ractx._ra9d238b95Then21()
	}
}
func (__ractx *_ra9d238b95Ctx) _ra9d238b95Step22() {
	__ractx.v0.skills = __ractx.v4.skills
	__ractx.v0.personas = __ractx.v4.personas
}
func (__ractx *_ra9d238b95Ctx) execute() {
	__ractx._ra9d238b95Step1()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra9d238b95Step2()
	__ractx._ra9d238b95If3()
	__ractx._ra9d238b95Step6()
	__ractx._ra9d238b95If7()
	{
		__ractx.v5 = *new(storedCatalog)
	}
	__ractx._ra9d238b95If11()
	__ractx._ra9d238b95If15()
	__ractx._ra9d238b95If18()
	__ractx._ra9d238b95Step22()
	{
		__ractx.t1 = nil
		panic(_ra9d238b95Return)
	}
}

var _ra9d238b95Return = &struct{}{}

type _ra9d238b95Loop struct {
	id        int
	breakLoop bool
}

func _ra9d238b95RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9d238b95RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9d238b95Return {
		panic(value)
	}
}
func _ra9d238b95RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9d238b95RecoverLoop(id, recover())
	}()
	fn()
	return
}
