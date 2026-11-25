package bash

import (
	"fmt"
	"strconv"
)

func (__ractx *_rad5693f9Ctx) _rad5693f9CaseBody12() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = strconv.Itoa(__ractx.v10)+"\n", nil, nil
		panic(_rad5693f9Return)
	}
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Case13() bool {
	return __ractx.t12 == wcBytes
}
func (__ractx *_rad5693f9Ctx) _rad5693f9CaseBody14() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = strconv.Itoa(len(__ractx.v6))+"\n", nil, nil
		panic(_rad5693f9Return)
	}
}
func (__ractx *_rad5693f9Ctx) _rad5693f9SwitchDefault15() {
	{
		__ractx.t3, __ractx.t4, __ractx.t5 = fmt.Sprintf("%d %d %d\n", __ractx.v9, __ractx.v10, len(__ractx.v6)), nil, nil
		panic(_rad5693f9Return)
	}
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Case16() {
	if __ractx._rad5693f9Case13() {
		__ractx._rad5693f9CaseBody14()
		return
	} else {
		__ractx._rad5693f9SwitchDefault15()
	}
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Case17() {
	if __ractx._rad5693f9Case11() {
		__ractx._rad5693f9CaseBody12()
		return
	} else {
		__ractx._rad5693f9Case16()
	}
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Case18() {
	if __ractx._rad5693f9Case9() {
		__ractx._rad5693f9CaseBody10()
		return
	} else {
		__ractx._rad5693f9Case17()
	}
}
func (__ractx *_rad5693f9Ctx) _rad5693f9Switch8() {
	__ractx.t12 = __ractx.v2
	__ractx._rad5693f9Case18()
}
func (__ractx *_rad5693f9Ctx) execute() {
	__ractx._rad5693f9Step1()
	__ractx._rad5693f9If2()
	__ractx._rad5693f9Step5()
	__ractx._rad5693f9Step6()
	__ractx._rad5693f9Step7()
	__ractx._rad5693f9Switch8()
}

var _rad5693f9Return = &struct{}{}

type _rad5693f9Loop struct {
	id        int
	breakLoop bool
}

func _rad5693f9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad5693f9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad5693f9Return {
		panic(value)
	}
}
func _rad5693f9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad5693f9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad5693f9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad5693f9Loop)
	if !_rad5693f9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
