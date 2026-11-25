package modelserver_test

import (
	"reassay/modelserver"
	"testing"
)

func _ra80b7fc73All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra80b7fc73Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestNewRequestIDIsUnique(t *testing.T) {
	__ractx := &_ra254b4cf2Ctx{v0: t}
	defer func() {
		value := recover()
		_ra254b4cf2RecoverReturn(value)
	}()
	defer func() {
		_ra254b4cf2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra254b4cf2Ctx struct {
	v0     *testing.T
	v1     map[string]bool
	v2     int
	v3     string
	defers []func()
}

func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Step1() {
	__ractx.v1 = map[string]bool{}
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Init3() {
	__ractx.v2 = 0
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Cond4() bool {
	return __ractx.v2 < 200
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Step6() {
	__ractx.v3 = modelserver.NewRequestID()
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Cond8() bool {
	return len(__ractx.v3) != 32
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Step10() {
	__ractx.v0.Fatalf("id length = %d, want 32: %q", len(__ractx.v3), __ractx.v3)
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Then9() {
	__ractx._ra254b4cf2Step10()
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2If7() {
	if __ractx._ra254b4cf2Cond8() {
		__ractx._ra254b4cf2Then9()
	}
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Cond12() bool {
	return __ractx.v1[__ractx.v3]
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Step14() {
	__ractx.v0.Fatalf("id collision: %s", __ractx.v3)
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Then13() {
	__ractx._ra254b4cf2Step14()
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2If11() {
	if __ractx._ra254b4cf2Cond12() {
		__ractx._ra254b4cf2Then13()
	}
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Step15() {
	__ractx.v1[__ractx.v3] = true
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Loop5() {
	__ractx._ra254b4cf2Step6()
	__ractx._ra254b4cf2If7()
	__ractx._ra254b4cf2If11()
	__ractx._ra254b4cf2Step15()
}
func (__ractx *_ra254b4cf2Ctx) _ra254b4cf2Post16() {
	__ractx.v2++
}
