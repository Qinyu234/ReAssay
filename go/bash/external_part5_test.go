package bash

import "context"

func (__ractx *_raedc44319Ctx) _raedc44319Step6() {
	stubFingerprints(__ractx.v0, "SAME")
	_, __ractx.v3, __ractx.v4, __ractx.v2 = runExternal(context.Background(),
		__ractx.v1, "", testMount(), []string{"go", "version"}, nil)
}
func (__ractx *_raedc44319Ctx) _raedc44319Cond8() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raedc44319Ctx) _raedc44319Step10() {
	__ractx.v0.Fatalf("rejected even though the state did not change: %v", __ractx.v2)
}
func (__ractx *_raedc44319Ctx) _raedc44319Then9() {
	__ractx._raedc44319Step10()
}
func (__ractx *_raedc44319Ctx) _raedc44319If7() {
	if __ractx._raedc44319Cond8() {
		__ractx._raedc44319Then9()
	}
}
func (__ractx *_raedc44319Ctx) _raedc44319Cond12() bool {
	return __ractx.v3 != 0
}
func (__ractx *_raedc44319Ctx) _raedc44319Step14() {
	__ractx.v0.Fatalf("exit = %d", __ractx.v3)
}
func (__ractx *_raedc44319Ctx) _raedc44319Then13() {
	__ractx._raedc44319Step14()
}
func (__ractx *_raedc44319Ctx) _raedc44319If11() {
	if __ractx._raedc44319Cond12() {
		__ractx._raedc44319Then13()
	}
}
func (__ractx *_raedc44319Ctx) _raedc44319Cond16() bool {
	return len(__ractx.v4) != 0
}
func (__ractx *_raedc44319Ctx) _raedc44319Step18() {
	__ractx.v0.Fatalf("go version must not produce instruction pairs: %v", __ractx.v4)
}
func (__ractx *_raedc44319Ctx) _raedc44319Then17() {
	__ractx._raedc44319Step18()
}
func (__ractx *_raedc44319Ctx) _raedc44319If15() {
	if __ractx._raedc44319Cond16() {
		__ractx._raedc44319Then17()
	}
}
func (__ractx *_raedc44319Ctx) execute() {
	__ractx._raedc44319Step1()
	__ractx._raedc44319If2()
	__ractx._raedc44319Step6()
	__ractx._raedc44319If7()
	__ractx._raedc44319If11()
	__ractx._raedc44319If15()
}

var _raedc44319Return = &struct{}{}

type _raedc44319Loop struct {
	id        int
	breakLoop bool
}

func _raedc44319RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raedc44319RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raedc44319Return {
		panic(value)
	}
}
func _raedc44319RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raedc44319RecoverLoop(id, recover())
	}()
	fn()
	return
}
