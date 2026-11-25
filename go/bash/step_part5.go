package bash

import "errors"

func (__ractx *_raa6156026Ctx) _raa6156026Then15() {
	{
		__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5 = __ractx.v0, "", false, false, nil
		panic(_raa6156026Return)
	}
}
func (__ractx *_raa6156026Ctx) _raa6156026If13() {
	if __ractx._raa6156026Cond14() {
		__ractx._raa6156026Then15()
	}
}
func (__ractx *_raa6156026Ctx) _raa6156026Cond17() bool {
	return __ractx.v6 == 0 || __ractx.v6 != len(__ractx.v0)-2
}
func (__ractx *_raa6156026Ctx) _raa6156026Then18() {
	{
		__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5 = nil,
			"", false, false, errors.New("redirect needs one target after the command")
		panic(_raa6156026Return)
	}
}
func (__ractx *_raa6156026Ctx) _raa6156026If16() {
	if __ractx._raa6156026Cond17() {
		__ractx._raa6156026Then18()
	}
}
func (__ractx *_raa6156026Ctx) _raa6156026Step19() {
	__ractx.v9 = __ractx.v0[len(__ractx.v0)-1]
}
func (__ractx *_raa6156026Ctx) _raa6156026Cond21() bool {
	return __ractx.v9.Kind != Word || __ractx.v9.Text == ""
}
func (__ractx *_raa6156026Ctx) _raa6156026Then22() {
	{
		__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4, __ractx.v5 = nil,
			"", false, false, errors.New("redirect needs one path")
		panic(_raa6156026Return)
	}
}
func (__ractx *_raa6156026Ctx) _raa6156026If20() {
	if __ractx._raa6156026Cond21() {
		__ractx._raa6156026Then22()
	}
}
func (__ractx *_raa6156026Ctx) execute() {
	__ractx._raa6156026Step1()
	__ractx._raa6156026Range2()
	__ractx._raa6156026If13()
	__ractx._raa6156026If16()
	__ractx._raa6156026Step19()
	__ractx._raa6156026If20()
	{
		__ractx.v1, __ractx.v2, __ractx.v3, __ractx.v4,
			__ractx.v5 = __ractx.v0[:__ractx.v6], __ractx.v9.Text, __ractx.v3, true, nil
		panic(_raa6156026Return)
	}
}

var _raa6156026Return = &struct{}{}

type _raa6156026Loop struct {
	id        int
	breakLoop bool
}

func _raa6156026RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa6156026RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa6156026Return {
		panic(value)
	}
}
func _raa6156026RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa6156026RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raa6156026RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa6156026Loop)
	if !_raa6156026LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
