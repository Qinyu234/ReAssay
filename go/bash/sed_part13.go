package bash

import "strings"

func (__ractx *_ra235871a6Ctx) _ra235871a6Loop4() {
	__ractx._ra235871a6Step5()
	__ractx._ra235871a6If6()
	__ractx._ra235871a6If11()
	__ractx._ra235871a6If14()
	__ractx._ra235871a6Step19()
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Range2() {
	__ractx._ra235871a6RangeValue3()
	for _, __ractx.v5 = range __ractx.t7 {
		if _ra235871a6RunLoop(1, func() {
			__ractx._ra235871a6Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Cond21() bool {
	return __ractx.v4
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Step23() {
	__ractx.v2 = append(__ractx.v2, __ractx.v3.String())
}
func (__ractx *_ra235871a6Ctx) _ra235871a6Then22() {
	__ractx._ra235871a6Step23()
}
func (__ractx *_ra235871a6Ctx) _ra235871a6If20() {
	if __ractx._ra235871a6Cond21() {
		__ractx._ra235871a6Then22()
	}
}
func (__ractx *_ra235871a6Ctx) execute() {
	{
		__ractx.v2 = *new([]string)
	}
	{
		__ractx.v3 = *new(strings.Builder)
	}
	__ractx._ra235871a6Step1()
	__ractx._ra235871a6Range2()
	__ractx._ra235871a6If20()
	{
		__ractx.t1 = __ractx.v2
		panic(_ra235871a6Return)
	}
}

var _ra235871a6Return = &struct{}{}

type _ra235871a6Loop struct {
	id        int
	breakLoop bool
}

func _ra235871a6RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra235871a6RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra235871a6Return {
		panic(value)
	}
}
func _ra235871a6RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra235871a6RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra235871a6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra235871a6Loop)
	if !_ra235871a6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra235871a6LoopMatches(signal _ra235871a6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra235871a6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
