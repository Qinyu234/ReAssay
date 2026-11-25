package executor

import (
	"strings"
	"testing"
)

func _ra8de1fd5fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8de1fd5fLoop)
	if !_ra8de1fd5fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8de1fd5fLoopMatches(signal _ra8de1fd5fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8de1fd5fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8de1fd5fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPlanPathScopedBashWriteIsDenied(t *testing.T) {
	__ractx := &_ra3b8c3187Ctx{v0: t}
	defer func() {
		value := recover()
		_ra3b8c3187RecoverReturn(value)
	}()
	defer func() {
		_ra3b8c3187RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3b8c3187Ctx struct {
	v0     *testing.T
	v1     Operation
	v2     error
	defers []func()
}

func (__ractx *_ra3b8c3187Ctx) _ra3b8c3187Step1() {
	__ractx.v1, __ractx.v2 = (&Executor{}).plan(pathScopedCapability(__ractx.v0),
		"s1", Call{ID: "call-scoped", Name: "bash", Arguments: `{"command":"echo hi > src/a.txt"}`})
}
func (__ractx *_ra3b8c3187Ctx) _ra3b8c3187Cond3() bool {
	return __ractx.v2 == nil || !__ractx.v1.Denied
}
func (__ractx *_ra3b8c3187Ctx) _ra3b8c3187Step5() {
	__ractx.v0.Fatalf("path-scoped bash write was not denied: op=%+v err=%v", __ractx.v1, __ractx.v2)
}
func (__ractx *_ra3b8c3187Ctx) _ra3b8c3187Then4() {
	__ractx._ra3b8c3187Step5()
}
func (__ractx *_ra3b8c3187Ctx) _ra3b8c3187If2() {
	if __ractx._ra3b8c3187Cond3() {
		__ractx._ra3b8c3187Then4()
	}
}
func (__ractx *_ra3b8c3187Ctx) _ra3b8c3187Cond7() bool {
	return !__ractx.v1.Writes || !strings.Contains(__ractx.v1.Reason, "scope")
}
func (__ractx *_ra3b8c3187Ctx) _ra3b8c3187Step9() {
	__ractx.v0.Fatalf("denial reason does not explain the write path scope: %+v", __ractx.v1)
}
func (__ractx *_ra3b8c3187Ctx) _ra3b8c3187Then8() {
	__ractx._ra3b8c3187Step9()
}
func (__ractx *_ra3b8c3187Ctx) _ra3b8c3187If6() {
	if __ractx._ra3b8c3187Cond7() {
		__ractx._ra3b8c3187Then8()
	}
}
func (__ractx *_ra3b8c3187Ctx) execute() {
	__ractx._ra3b8c3187Step1()
	__ractx._ra3b8c3187If2()
	__ractx._ra3b8c3187If6()
}

var _ra3b8c3187Return = &struct{}{}
