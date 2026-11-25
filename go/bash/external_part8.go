package bash

import "strings"

func (__ractx *_ra8606c566Ctx) _ra8606c566Cond11() bool {
	return __ractx.v6 == len(__ractx.v4) || !isProgram(__ractx.v4[__ractx.v6])
}
func (__ractx *_ra8606c566Ctx) _ra8606c566Then12() {
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = nil, nil, false
		panic(_ra8606c566Return)
	}
}
func (__ractx *_ra8606c566Ctx) _ra8606c566If10() {
	if __ractx._ra8606c566Cond11() {
		__ractx._ra8606c566Then12()
	}
}
func (__ractx *_ra8606c566Ctx) _ra8606c566Step13() {
	__ractx.v7 = append([]string(nil), __ractx.v4[:__ractx.v6]...)
}
func (__ractx *_ra8606c566Ctx) execute() {
	__ractx._ra8606c566Step1()
	__ractx._ra8606c566If2()
	__ractx._ra8606c566Step5()
	__ractx._ra8606c566For6()
	__ractx._ra8606c566If10()
	__ractx._ra8606c566Step13()
	{
		__ractx.t1, __ractx.t2, __ractx.t3 = __ractx.v4[__ractx.v6:], __ractx.v7, true
		panic(_ra8606c566Return)
	}
}

var _ra8606c566Return = &struct{}{}

type _ra8606c566Loop struct {
	id        int
	breakLoop bool
}

func _ra8606c566RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8606c566RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8606c566Return {
		panic(value)
	}
}
func _ra8606c566RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8606c566RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra8606c566RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8606c566Loop)
	if !_ra8606c566LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8606c566LoopMatches(signal _ra8606c566Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8606c566All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8606c566Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func isProgram(name string) bool {
	if Supported(name) {
		return true
	}
	return strings.HasPrefix(name, "./") && len(name) > 2
}
func Supported(name string) bool {
	return toolchainPrograms[name] || effectPrograms[name]
}
