package main

import (
	"bytes"
	"strings"
	"testing"
)

func _ra4dd5a425RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4dd5a425RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4dd5a425Return {
		panic(value)
	}
}
func _ra4dd5a425RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4dd5a425RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4dd5a425RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4dd5a425Loop)
	if !_ra4dd5a425LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4dd5a425LoopMatches(signal _ra4dd5a425Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4dd5a425All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4dd5a425Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestDefaultCommandOnlyValidates(t *testing.T) {
	t.Setenv("REASSAY_RUN_CASES", "")
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := run([]string{"-dir", "../../cases/testdata"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Set REASSAY_RUN_CASES=1") {
		t.Fatalf("missing opt-in guidance: %s", stdout.String())
	}
}
func TestJSONValidation(t *testing.T) {
	__ractx := &_raa8b27ed6Ctx{v0: t}
	defer func() {
		value := recover()
		_raa8b27ed6RecoverReturn(value)
	}()
	defer func() {
		_raa8b27ed6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa8b27ed6Ctx struct {
	v0     *testing.T
	v1     bytes.Buffer
	v2     bytes.Buffer
	v3     int
	v4     []outcome
	v5     error
	defers []func()
}

func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Step1() {
	__ractx.v0.Setenv("REASSAY_RUN_CASES", "")
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Step2() {
	__ractx.v3 = run([]string{"-dir", "../../cases/testdata", "-json", "-only", "rust-"}, &__ractx.v1, &__ractx.v2)
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Cond4() bool {
	return __ractx.v3 != 0
}
func (__ractx *_raa8b27ed6Ctx) _raa8b27ed6Step6() {
	__ractx.v0.Fatalf("exit=%d stderr=%s", __ractx.v3, __ractx.v2.String())
}
