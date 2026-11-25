package bash

import "strings"

func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Then5() {
	__ractx._rac1cca1d7Step6()
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7If3() {
	if __ractx._rac1cca1d7Cond4() {
		__ractx._rac1cca1d7Then5()
	}
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Cond8() bool {
	return __ractx.v2[0].Tier != 2 || __ractx.v2[0].Compensation != ""
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Step10() {
	__ractx.v0.Fatalf("push effect = %+v, want tier 2 with no compensation", __ractx.v2[0])
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Then9() {
	__ractx._rac1cca1d7Step10()
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7If7() {
	if __ractx._rac1cca1d7Cond8() {
		__ractx._rac1cca1d7Then9()
	}
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Cond12() bool {
	return !strings.Contains(__ractx.v2[0].Why, "remote")
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Step14() {
	__ractx.v0.Fatalf("Why = %q, should explain that the remote is invisible", __ractx.v2[0].Why)
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7Then13() {
	__ractx._rac1cca1d7Step14()
}
func (__ractx *_rac1cca1d7Ctx) _rac1cca1d7If11() {
	if __ractx._rac1cca1d7Cond12() {
		__ractx._rac1cca1d7Then13()
	}
}
func (__ractx *_rac1cca1d7Ctx) execute() {
	__ractx._rac1cca1d7Step1()
	__ractx._rac1cca1d7Step2()
	__ractx._rac1cca1d7If3()
	__ractx._rac1cca1d7If7()
	__ractx._rac1cca1d7If11()
}

var _rac1cca1d7Return = &struct{}{}

type _rac1cca1d7Loop struct {
	id        int
	breakLoop bool
}

func _rac1cca1d7RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac1cca1d7RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac1cca1d7Return {
		panic(value)
	}
}
func _rac1cca1d7RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac1cca1d7RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rac1cca1d7RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rac1cca1d7Loop)
	if !_rac1cca1d7LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rac1cca1d7LoopMatches(signal _rac1cca1d7Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rac1cca1d7All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
