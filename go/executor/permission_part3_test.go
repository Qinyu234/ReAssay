package executor

import (
	"reassay/perm"
	"testing"
)

var _ra1a2db9Return = &struct{}{}

type _ra1a2db9Loop struct {
	id        int
	breakLoop bool
}

func _ra1a2db9RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra1a2db9RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra1a2db9Return {
		panic(value)
	}
}
func _ra1a2db9RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra1a2db9RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra1a2db9RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra1a2db9Loop)
	if !_ra1a2db9LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra1a2db9LoopMatches(signal _ra1a2db9Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra1a2db9All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra1a2db9Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestConfiguredCapabilitySemanticsUnchanged(t *testing.T) {
	__ractx := &_ra7a76d10aCtx{v0: t}
	defer func() {
		value := recover()
		_ra7a76d10aRecoverReturn(value)
	}()
	defer func() {
		_ra7a76d10aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7a76d10aCtx struct {
	v0     *testing.T
	v1     perm.Capability
	v2     *Executor
	v3     perm.Capability
	v4     error
	defers []func()
}

func (__ractx *_ra7a76d10aCtx) _ra7a76d10aStep1() {
	__ractx.v1 = readOnlyCapability(__ractx.v0)
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aStep2() {
	__ractx.v2 = &Executor{capability: &__ractx.v1}
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aStep3() {
	__ractx.v3, __ractx.v4 = __ractx.v2.Capability("s1")
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aStep7() {
	__ractx.v0.Fatalf("get static capability: %v", __ractx.v4)
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aThen6() {
	__ractx._ra7a76d10aStep7()
}
