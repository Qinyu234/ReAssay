package executor

import "testing"

func (__ractx *_ra635d160cCtx) _ra635d160cStep14() {
	__ractx.v0.Fatalf("%q should be invalid", __ractx.v2)
}
func (__ractx *_ra635d160cCtx) _ra635d160cThen13() {
	__ractx._ra635d160cStep14()
}
func (__ractx *_ra635d160cCtx) _ra635d160cIf11() {
	if __ractx._ra635d160cCond12() {
		__ractx._ra635d160cThen13()
	}
}
func (__ractx *_ra635d160cCtx) _ra635d160cLoop10() {
	__ractx._ra635d160cIf11()
}
func (__ractx *_ra635d160cCtx) _ra635d160cRange8() {
	__ractx._ra635d160cRangeValue9()
	for _, __ractx.v2 = range __ractx.t5 {
		if _ra635d160cRunLoop(2, func() {
			__ractx._ra635d160cLoop10()
		}) {
			return
		}
	}
}
func (__ractx *_ra635d160cCtx) execute() {
	__ractx._ra635d160cRange1()
	__ractx._ra635d160cRange8()
}

var _ra635d160cReturn = &struct{}{}

type _ra635d160cLoop struct {
	id        int
	breakLoop bool
}

func _ra635d160cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra635d160cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra635d160cReturn {
		panic(value)
	}
}
func _ra635d160cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra635d160cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra635d160cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra635d160cLoop)
	if !_ra635d160cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra635d160cLoopMatches(signal _ra635d160cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra635d160cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra635d160cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestOpenRejectsMissingRoot(t *testing.T) {
	if _, err := Open(Config{}); err == nil {
		t.Fatal("Open should fail without root")
	}
}
func TestDefaultOwnerIsValid(t *testing.T) {
	if !validMountName(defaultOwner()) {
		t.Fatalf("default owner %q is invalid", defaultOwner())
	}
}
