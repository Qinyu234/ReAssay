package executor

import (
	"reassay/perm"
	"testing"
)

type _ra3b8c3187Loop struct {
	id        int
	breakLoop bool
}

func _ra3b8c3187RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3b8c3187RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3b8c3187Return {
		panic(value)
	}
}
func _ra3b8c3187RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3b8c3187RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3b8c3187RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3b8c3187Loop)
	if !_ra3b8c3187LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3b8c3187LoopMatches(signal _ra3b8c3187Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3b8c3187All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3b8c3187Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestPlanAllowsDefaultWrite(t *testing.T) {
	__ractx := &_ra76b1342eCtx{v0: t}
	defer func() {
		value := recover()
		_ra76b1342eRecoverReturn(value)
	}()
	defer func() {
		_ra76b1342eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra76b1342eCtx struct {
	v0     *testing.T
	v1     perm.Capability
	v2     error
	v3     Operation
	defers []func()
}

func (__ractx *_ra76b1342eCtx) _ra76b1342eStep1() {
	__ractx.v1, __ractx.v2 = localCapability("s1")
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eStep5() {
	__ractx.v0.Fatalf("create default capability: %v", __ractx.v2)
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eThen4() {
	__ractx._ra76b1342eStep5()
}
func (__ractx *_ra76b1342eCtx) _ra76b1342eIf2() {
	if __ractx._ra76b1342eCond3() {
		__ractx._ra76b1342eThen4()
	}
}
