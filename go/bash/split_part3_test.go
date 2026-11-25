package bash

import "reflect"

func (__ractx *_rae150cf90Ctx) _rae150cf90If1() {
	__ractx._rae150cf90IfInit3()
	if __ractx._rae150cf90Cond2() {
		__ractx._rae150cf90Then4()
	}
}
func (__ractx *_rae150cf90Ctx) _rae150cf90Cond7() bool {
	return __ractx.v4 != nil || len(__ractx.v3) != 0
}
func (__ractx *_rae150cf90Ctx) _rae150cf90IfInit8() {
	__ractx.v3, __ractx.v4 = Split(" \t  ")
}
func (__ractx *_rae150cf90Ctx) _rae150cf90Step10() {
	__ractx.v0.Fatalf("blank line: %v %v", __ractx.v3, __ractx.v4)
}
func (__ractx *_rae150cf90Ctx) _rae150cf90Then9() {
	__ractx._rae150cf90Step10()
}
func (__ractx *_rae150cf90Ctx) _rae150cf90If6() {
	__ractx._rae150cf90IfInit8()
	if __ractx._rae150cf90Cond7() {
		__ractx._rae150cf90Then9()
	}
}
func (__ractx *_rae150cf90Ctx) _rae150cf90Cond12() bool {
	return !reflect.DeepEqual(__ractx.v5, __ractx.v6)
}
func (__ractx *_rae150cf90Ctx) _rae150cf90IfInit13() {
	__ractx.v5, __ractx.v6 = wordList(__ractx.v0, "  a\t b   c "), []string{"a", "b", "c"}
}
func (__ractx *_rae150cf90Ctx) _rae150cf90Step15() {
	__ractx.v0.Fatalf("got %q want %q", __ractx.v5, __ractx.v6)
}
func (__ractx *_rae150cf90Ctx) _rae150cf90Then14() {
	__ractx._rae150cf90Step15()
}
func (__ractx *_rae150cf90Ctx) _rae150cf90If11() {
	__ractx._rae150cf90IfInit13()
	if __ractx._rae150cf90Cond12() {
		__ractx._rae150cf90Then14()
	}
}
func (__ractx *_rae150cf90Ctx) execute() {
	__ractx._rae150cf90If1()
	__ractx._rae150cf90If6()
	__ractx._rae150cf90If11()
}

var _rae150cf90Return = &struct{}{}

type _rae150cf90Loop struct {
	id        int
	breakLoop bool
}

func _rae150cf90RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae150cf90RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae150cf90Return {
		panic(value)
	}
}
func _rae150cf90RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae150cf90RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae150cf90RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae150cf90Loop)
	if !_rae150cf90LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae150cf90LoopMatches(signal _rae150cf90Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
