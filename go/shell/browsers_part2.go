package shell

import "path/filepath"

func (__ractx *_rabbb963b4Ctx) _rabbb963b4Cond15() bool {
	return __ractx.v7 != ""
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Step17() {
	__ractx.v3(filepath.Join(__ractx.v7, "Google", "Chrome", "Application", "chrome.exe"), "Google Chrome")
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Then16() {
	__ractx._rabbb963b4Step17()
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4If14() {
	if __ractx._rabbb963b4Cond15() {
		__ractx._rabbb963b4Then16()
	}
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Loop13() {
	__ractx._rabbb963b4If14()
}
func (__ractx *_rabbb963b4Ctx) _rabbb963b4Range11() {
	__ractx._rabbb963b4RangeValue12()
	for _, __ractx.v7 = range __ractx.t10 {
		if _rabbb963b4RunLoop(2, func() {
			__ractx._rabbb963b4Loop13()
		}) {
			return
		}
	}
}
func (__ractx *_rabbb963b4Ctx) execute() {
	{
		__ractx.v1 = *new([]candidate)
	}
	__ractx._rabbb963b4Step1()
	__ractx._rabbb963b4Step2()
	__ractx._rabbb963b4Range3()
	__ractx._rabbb963b4Step10()
	__ractx._rabbb963b4Range11()
	{
		__ractx.t0 = __ractx.v1
		panic(_rabbb963b4Return)
	}
}

var _rabbb963b4Return = &struct{}{}

type _rabbb963b4Loop struct {
	id        int
	breakLoop bool
}

func _rabbb963b4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabbb963b4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabbb963b4Return {
		panic(value)
	}
}
func _rabbb963b4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabbb963b4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabbb963b4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabbb963b4Loop)
	if !_rabbb963b4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabbb963b4LoopMatches(signal _rabbb963b4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabbb963b4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
