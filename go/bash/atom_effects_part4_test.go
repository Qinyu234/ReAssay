package bash

import "reflect"

func (__ractx *_rad3fa8785Ctx) _rad3fa8785RangeValue16() {
	__ractx.t8 = __ractx.v4
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Cond19() bool {
	return !reflect.DeepEqual(__ractx.v4[__ractx.v5], __ractx.v2.want[__ractx.v5])
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Step21() {
	__ractx.v0.Fatalf("%q: effects[%d] = %+v, want %+v",
		__ractx.v2.script, __ractx.v5, __ractx.v4[__ractx.v5], __ractx.v2.want[__ractx.v5])
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Then20() {
	__ractx._rad3fa8785Step21()
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785If18() {
	if __ractx._rad3fa8785Cond19() {
		__ractx._rad3fa8785Then20()
	}
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Loop17() {
	__ractx._rad3fa8785If18()
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Range15() {
	__ractx._rad3fa8785RangeValue16()
	for __ractx.v5 = range __ractx.t8 {
		if _rad3fa8785RunLoop(2, func() {
			__ractx._rad3fa8785Loop17()
		}) {
			return
		}
	}
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Loop4() {
	__ractx._rad3fa8785Step5()
	__ractx._rad3fa8785If6()
	__ractx._rad3fa8785Step10()
	__ractx._rad3fa8785If11()
	__ractx._rad3fa8785Range15()
}
func (__ractx *_rad3fa8785Ctx) _rad3fa8785Range2() {
	__ractx._rad3fa8785RangeValue3()
	for _, __ractx.v2 = range __ractx.t7 {
		if _rad3fa8785RunLoop(1, func() {
			__ractx._rad3fa8785Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_rad3fa8785Ctx) execute() {
	__ractx._rad3fa8785Step1()
	__ractx._rad3fa8785Range2()
}

var _rad3fa8785Return = &struct{}{}

type _rad3fa8785Loop struct {
	id        int
	breakLoop bool
}

func _rad3fa8785RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rad3fa8785RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rad3fa8785Return {
		panic(value)
	}
}
func _rad3fa8785RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rad3fa8785RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rad3fa8785RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rad3fa8785Loop)
	if !_rad3fa8785LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rad3fa8785LoopMatches(signal _rad3fa8785Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
