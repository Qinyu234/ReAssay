package bash

import "fmt"

func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51If8() {
	if __ractx._ra8b9d1b51Cond9() {
		__ractx._ra8b9d1b51Then10()
	}
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51Step11() {
	__ractx.v4.count = __ractx.v5
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51CaseBody6() {
	__ractx._ra8b9d1b51Step7()
	__ractx._ra8b9d1b51If8()
	__ractx._ra8b9d1b51Step11()
	{
		__ractx.t2, __ractx.t3 = __ractx.v4, nil
		panic(_ra8b9d1b51Return)
	}
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51SwitchEnd12() {
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51Case13() {
	if __ractx._ra8b9d1b51Case5() {
		__ractx._ra8b9d1b51CaseBody6()
		return
	} else {
		__ractx._ra8b9d1b51SwitchEnd12()
	}
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51Case14() {
	if __ractx._ra8b9d1b51Case3() {
		__ractx._ra8b9d1b51CaseBody4()
		return
	} else {
		__ractx._ra8b9d1b51Case13()
	}
}
func (__ractx *_ra8b9d1b51Ctx) _ra8b9d1b51Switch2() {
	__ractx._ra8b9d1b51Case14()
}
func (__ractx *_ra8b9d1b51Ctx) execute() {
	__ractx._ra8b9d1b51Step1()
	__ractx._ra8b9d1b51Switch2()
	{
		__ractx.t2, __ractx.t3 = stage{}, fmt.Errorf("%s takes -n N", __ractx.v0)
		panic(_ra8b9d1b51Return)
	}
}

var _ra8b9d1b51Return = &struct{}{}

type _ra8b9d1b51Loop struct {
	id        int
	breakLoop bool
}

func _ra8b9d1b51RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8b9d1b51RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8b9d1b51Return {
		panic(value)
	}
}
func _ra8b9d1b51RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8b9d1b51RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8b9d1b51RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8b9d1b51Loop)
	if !_ra8b9d1b51LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8b9d1b51LoopMatches(signal _ra8b9d1b51Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8b9d1b51All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
