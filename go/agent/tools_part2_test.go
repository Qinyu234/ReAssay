package agent

import "context"

func (__ractx *_rabaa73e74Ctx) _rabaa73e74If11() {
	if __ractx._rabaa73e74Cond12() {
		__ractx._rabaa73e74Then13()
	}
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Loop10() {
	__ractx._rabaa73e74If11()
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Range8() {
	__ractx._rabaa73e74RangeValue9()
	for __ractx.v4, __ractx.v5 = range __ractx.t8 {
		if _rabaa73e74RunLoop(1, func() {
			__ractx._rabaa73e74Loop10()
		}) {
			return
		}
	}
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Cond16() bool {
	return __ractx.v6.ExitCode == 0
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74IfInit17() {
	__ractx.v6 = __ractx.v1.Todo(context.Background(), []TodoItem{{Content: "x", Status: "blocked"}})
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Step19() {
	__ractx.v0.Fatal("unknown status accepted")
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74Then18() {
	__ractx._rabaa73e74Step19()
}
func (__ractx *_rabaa73e74Ctx) _rabaa73e74If15() {
	__ractx._rabaa73e74IfInit17()
	if __ractx._rabaa73e74Cond16() {
		__ractx._rabaa73e74Then18()
	}
}
func (__ractx *_rabaa73e74Ctx) execute() {
	__ractx._rabaa73e74Step1()
	__ractx._rabaa73e74Step2()
	__ractx._rabaa73e74If3()
	__ractx._rabaa73e74Step7()
	__ractx._rabaa73e74Range8()
	__ractx._rabaa73e74If15()
}

var _rabaa73e74Return = &struct{}{}

type _rabaa73e74Loop struct {
	id        int
	breakLoop bool
}

func _rabaa73e74RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabaa73e74RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabaa73e74Return {
		panic(value)
	}
}
func _rabaa73e74RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabaa73e74RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabaa73e74RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabaa73e74Loop)
	if !_rabaa73e74LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabaa73e74LoopMatches(signal _rabaa73e74Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabaa73e74All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
