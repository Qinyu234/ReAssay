package auth

import "testing"

func (__ractx *_ra60897dcbCtx) _ra60897dcbStep15() {
	__ractx.v0.Run(__ractx.v7.name, func(t *testing.T) {
		if err := __ractx.v7.right.Within(__ractx.v1); err == nil {
			t.Fatalf("%+v must not be ⊆ empty Rights", __ractx.v7.right)
		}
	})
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbLoop14() {
	__ractx._ra60897dcbStep15()
}
func (__ractx *_ra60897dcbCtx) _ra60897dcbRange12() {
	__ractx._ra60897dcbRangeValue13()
	for _, __ractx.v7 = range __ractx.t10 {
		if _ra60897dcbRunLoop(2, func() {
			__ractx._ra60897dcbLoop14()
		}) {
			return
		}
	}
}
func (__ractx *_ra60897dcbCtx) execute() {
	__ractx._ra60897dcbStep1()
	__ractx._ra60897dcbStep2()
	__ractx._ra60897dcbRange3()
	__ractx._ra60897dcbStep11()
	__ractx._ra60897dcbRange12()
}

var _ra60897dcbReturn = &struct{}{}

type _ra60897dcbLoop struct {
	id        int
	breakLoop bool
}

func _ra60897dcbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra60897dcbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra60897dcbReturn {
		panic(value)
	}
}
func _ra60897dcbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra60897dcbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra60897dcbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra60897dcbLoop)
	if !_ra60897dcbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra60897dcbLoopMatches(signal _ra60897dcbLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra60897dcbAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra60897dcbAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
