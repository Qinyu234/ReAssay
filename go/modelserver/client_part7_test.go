package modelserver_test

import "strings"

func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73If15() {
	if __ractx._ra80b7fc73Cond16() {
		__ractx._ra80b7fc73Then17()
	}
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Cond20() bool {
	return !strings.Contains(__ractx.v6, "model service is down")
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step22() {
	__ractx.v0.Fatalf("the error does not contain the error field: %s", __ractx.v6)
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Then21() {
	__ractx._ra80b7fc73Step22()
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73If19() {
	if __ractx._ra80b7fc73Cond20() {
		__ractx._ra80b7fc73Then21()
	}
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Cond24() bool {
	return !strings.Contains(__ractx.v6, "…")
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Step26() {
	__ractx.v0.Fatalf("the long error was not truncated: %s", __ractx.v6)
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73Then25() {
	__ractx._ra80b7fc73Step26()
}
func (__ractx *_ra80b7fc73Ctx) _ra80b7fc73If23() {
	if __ractx._ra80b7fc73Cond24() {
		__ractx._ra80b7fc73Then25()
	}
}
func (__ractx *_ra80b7fc73Ctx) execute() {
	__ractx._ra80b7fc73Step1()
	__ractx._ra80b7fc73Step2()
	__ractx._ra80b7fc73Step3()
	__ractx._ra80b7fc73Step4()
	__ractx._ra80b7fc73Step5()
	__ractx._ra80b7fc73If6()
	__ractx._ra80b7fc73If10()
	__ractx._ra80b7fc73Step14()
	__ractx._ra80b7fc73If15()
	__ractx._ra80b7fc73If19()
	__ractx._ra80b7fc73If23()
}

var _ra80b7fc73Return = &struct{}{}

type _ra80b7fc73Loop struct {
	id        int
	breakLoop bool
}

func _ra80b7fc73RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra80b7fc73RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra80b7fc73Return {
		panic(value)
	}
}
func _ra80b7fc73RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra80b7fc73RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra80b7fc73RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra80b7fc73Loop)
	if !_ra80b7fc73LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra80b7fc73LoopMatches(signal _ra80b7fc73Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
