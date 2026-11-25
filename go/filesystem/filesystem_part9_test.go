package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func _ra29a14dfRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra29a14dfRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra29a14dfRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra29a14dfLoop)
	if !_ra29a14dfLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra29a14dfLoopMatches(signal _ra29a14dfLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra29a14dfAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra29a14dfAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestOrRunsOnFailureAndSkipsOnSuccess(t *testing.T) {
	__ractx := &_rafa72566dCtx{v0: t}
	defer func() {
		value := recover()
		_rafa72566dRecoverReturn(value)
	}()
	defer func() {
		_rafa72566dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rafa72566dCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.World
	v3     Reply
	v4     string
	v5     bool
	defers []func()
}

func (__ractx *_rafa72566dCtx) _rafa72566dStep1() {
	__ractx.v1, __ractx.v2, _ = newManager(__ractx.v0, map[string]string{"a.txt": "x\n"})
}
func (__ractx *_rafa72566dCtx) _rafa72566dStep2() {
	__ractx.v3 = __ractx.v1.Run(context.Background(), "cat missing.txt || echo fallback > out.txt", "")
}
func (__ractx *_rafa72566dCtx) _rafa72566dCond4() bool {
	return __ractx.v3.Exit != 0
}
func (__ractx *_rafa72566dCtx) _rafa72566dStep6() {
	__ractx.v0.Fatalf("exit = %d, err = %v", __ractx.v3.Exit, __ractx.v3.Err)
}
func (__ractx *_rafa72566dCtx) _rafa72566dThen5() {
	__ractx._rafa72566dStep6()
}
func (__ractx *_rafa72566dCtx) _rafa72566dIf3() {
	if __ractx._rafa72566dCond4() {
		__ractx._rafa72566dThen5()
	}
}
func (__ractx *_rafa72566dCtx) _rafa72566dCond8() bool {
	return __ractx.v4 != "fallback\n"
}
func (__ractx *_rafa72566dCtx) _rafa72566dIfInit9() {
	__ractx.v4, _ = __ractx.v2.Read("out.txt")
}
func (__ractx *_rafa72566dCtx) _rafa72566dStep11() {
	__ractx.v0.Fatalf("out.txt = %q", __ractx.v4)
}
func (__ractx *_rafa72566dCtx) _rafa72566dThen10() {
	__ractx._rafa72566dStep11()
}
