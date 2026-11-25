package main

import (
	"bytes"
	"strings"
	"testing"
)

func _raa8b27ed6RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa8b27ed6Loop)
	if !_raa8b27ed6LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa8b27ed6LoopMatches(signal _raa8b27ed6Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa8b27ed6All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa8b27ed6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestListAndInvalidDirectory(t *testing.T) {
	__ractx := &_ra4d975abfCtx{v0: t}
	defer func() {
		value := recover()
		_ra4d975abfRecoverReturn(value)
	}()
	defer func() {
		_ra4d975abfRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4d975abfCtx struct {
	v0     *testing.T
	v1     bytes.Buffer
	v2     bytes.Buffer
	v3     int
	v4     int
	defers []func()
}

func (__ractx *_ra4d975abfCtx) _ra4d975abfCond2() bool {
	return __ractx.v3 != 0
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfIfInit3() {
	__ractx.v3 = run([]string{"-dir", "../../cases/testdata", "-list"}, &__ractx.v1, &__ractx.v2)
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfStep5() {
	__ractx.v0.Fatalf("exit=%d stderr=%s", __ractx.v3, __ractx.v2.String())
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfThen4() {
	__ractx._ra4d975abfStep5()
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfIf1() {
	__ractx._ra4d975abfIfInit3()
	if __ractx._ra4d975abfCond2() {
		__ractx._ra4d975abfThen4()
	}
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfCond7() bool {
	return !strings.Contains(__ractx.v1.String(), "python-columnar-window")
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfStep9() {
	__ractx.v0.Fatalf("fixture missing from list: %s", __ractx.v1.String())
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfThen8() {
	__ractx._ra4d975abfStep9()
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfIf6() {
	if __ractx._ra4d975abfCond7() {
		__ractx._ra4d975abfThen8()
	}
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfStep10() {
	__ractx.v1.Reset()
}
func (__ractx *_ra4d975abfCtx) _ra4d975abfStep11() {
	__ractx.v2.Reset()
}
