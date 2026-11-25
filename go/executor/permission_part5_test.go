package executor

import (
	"strings"
	"testing"
)

func _ra7a76d10aAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPlanDeniesWriteWithoutPermission(t *testing.T) {
	__ractx := &_ra8de1fd5fCtx{v0: t}
	defer func() {
		value := recover()
		_ra8de1fd5fRecoverReturn(value)
	}()
	defer func() {
		_ra8de1fd5fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8de1fd5fCtx struct {
	v0     *testing.T
	v1     Operation
	v2     error
	defers []func()
}

func (__ractx *_ra8de1fd5fCtx) _ra8de1fd5fStep1() {
	__ractx.v1, __ractx.v2 = (&Executor{}).plan(readOnlyCapability(__ractx.v0),
		"s1", Call{ID: "call-write", Name: "write", Arguments: `{"path":"a.txt","content":"hacked\n"}`})
}
func (__ractx *_ra8de1fd5fCtx) _ra8de1fd5fCond3() bool {
	return __ractx.v2 == nil || !__ractx.v1.Denied
}
func (__ractx *_ra8de1fd5fCtx) _ra8de1fd5fStep5() {
	__ractx.v0.Fatalf("write under a read-only capability was not denied: op=%+v err=%v", __ractx.v1, __ractx.v2)
}
func (__ractx *_ra8de1fd5fCtx) _ra8de1fd5fThen4() {
	__ractx._ra8de1fd5fStep5()
}
func (__ractx *_ra8de1fd5fCtx) _ra8de1fd5fIf2() {
	if __ractx._ra8de1fd5fCond3() {
		__ractx._ra8de1fd5fThen4()
	}
}
func (__ractx *_ra8de1fd5fCtx) _ra8de1fd5fCond7() bool {
	return !strings.Contains(__ractx.v1.Reason, "write permission")
}
func (__ractx *_ra8de1fd5fCtx) _ra8de1fd5fStep9() {
	__ractx.v0.Fatalf("denial reason = %q", __ractx.v1.Reason)
}
func (__ractx *_ra8de1fd5fCtx) _ra8de1fd5fThen8() {
	__ractx._ra8de1fd5fStep9()
}
func (__ractx *_ra8de1fd5fCtx) _ra8de1fd5fIf6() {
	if __ractx._ra8de1fd5fCond7() {
		__ractx._ra8de1fd5fThen8()
	}
}
func (__ractx *_ra8de1fd5fCtx) execute() {
	__ractx._ra8de1fd5fStep1()
	__ractx._ra8de1fd5fIf2()
	__ractx._ra8de1fd5fIf6()
}

var _ra8de1fd5fReturn = &struct{}{}

type _ra8de1fd5fLoop struct {
	id        int
	breakLoop bool
}

func _ra8de1fd5fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8de1fd5fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8de1fd5fReturn {
		panic(value)
	}
}
func _ra8de1fd5fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra8de1fd5fRecoverLoop(id, recover())
	}()
	fn()
	return
}
