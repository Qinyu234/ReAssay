package auth_test

import (
	"reassay/auth"
	"reflect"
	"testing"
)

func _ra30d03f1fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra30d03f1fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra30d03f1fReturn {
		panic(value)
	}
}
func _ra30d03f1fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra30d03f1fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra30d03f1fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra30d03f1fLoop)
	if !_ra30d03f1fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra30d03f1fLoopMatches(signal _ra30d03f1fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra30d03f1fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra30d03f1fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestExternalGrantValidation(t *testing.T) {
	invalid := []auth.Options{{MaxBytes: -2}, {MaxAtoms: -2},
		{Read: []string{"../etc"}}, {Write: []string{"a/../../b"}}, {Exec: []string{"/usr/bin/git"}}}
	for _, opts := range invalid {
		if _, err := auth.Grant(opts); err == nil {
			t.Fatalf("Grant(%+v) should fail", opts)
		}
	}
}
func TestExternalRightsHasNoExportedFields(t *testing.T) {
	__ractx := &_ra89f6012bCtx{v0: t}
	defer func() {
		value := recover()
		_ra89f6012bRecoverReturn(value)
	}()
	defer func() {
		_ra89f6012bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra89f6012bCtx struct {
	v0     *testing.T
	v1     reflect.Type
	v2     int
	v3     reflect.StructField
	v4     reflect.Type
	v5     int
	defers []func()
}

func (__ractx *_ra89f6012bCtx) _ra89f6012bStep1() {
	__ractx.v1 = reflect.TypeOf(auth.Rights{})
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bCond3() bool {
	return __ractx.v1.NumField() == 0
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bStep5() {
	__ractx.v0.Fatal("Rights must not become an empty struct")
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bThen4() {
	__ractx._ra89f6012bStep5()
}
