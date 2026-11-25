package executor

import (
	"reassay/agent"
	"strings"
	"testing"
)

func _rae5da76cdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae5da76cdReturn {
		panic(value)
	}
}
func _rae5da76cdRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae5da76cdRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae5da76cdRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae5da76cdLoop)
	if !_rae5da76cdLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae5da76cdLoopMatches(signal _rae5da76cdLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae5da76cdAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae5da76cdAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestDeniedResultIsChineseDenial(t *testing.T) {
	__ractx := &_ra8d3aa02bCtx{v0: t}
	defer func() {
		value := recover()
		_ra8d3aa02bRecoverReturn(value)
	}()
	defer func() {
		_ra8d3aa02bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8d3aa02bCtx struct {
	v0     *testing.T
	v1     agent.Result
	v2     string
	defers []func()
}

func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bStep1() {
	__ractx.v1 = deniedResult(Operation{Reason: "irreversible operation has no checkpoint and was denied"})
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bCond3() bool {
	return __ractx.v1.ExitCode != -1
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bStep5() {
	__ractx.v0.Fatalf("denial exit code = %d", __ractx.v1.ExitCode)
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bThen4() {
	__ractx._ra8d3aa02bStep5()
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bIf2() {
	if __ractx._ra8d3aa02bCond3() {
		__ractx._ra8d3aa02bThen4()
	}
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bCond7() bool {
	return !strings.Contains(__ractx.v1.Output, "permission denied") || !strings.Contains(__ractx.v1.Output, "checkpoint")
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bStep9() {
	__ractx.v0.Fatalf("denial output = %q", __ractx.v1.Output)
}
func (__ractx *_ra8d3aa02bCtx) _ra8d3aa02bThen8() {
	__ractx._ra8d3aa02bStep9()
}
