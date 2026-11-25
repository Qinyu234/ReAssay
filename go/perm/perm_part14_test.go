package perm

import (
	"reflect"
	"strings"
	"testing"
)

func _ra164738baAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra164738baAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestNoCredentialsField(t *testing.T) {
	__ractx := &_ra44443039Ctx{v0: t}
	defer func() {
		value := recover()
		_ra44443039RecoverReturn(value)
	}()
	defer func() {
		_ra44443039RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra44443039Ctx struct {
	v0     *testing.T
	v1     []string
	v2     []reflect.Type
	v3     reflect.Type
	v4     int
	v5     string
	v6     string
	defers []func()
	t8     []reflect.Type
	t9     []string
}

func (__ractx *_ra44443039Ctx) _ra44443039Step1() {
	__ractx.v1 = []string{"credential", "secret", "password", "token", "apikey", "api_key"}
}
func (__ractx *_ra44443039Ctx) _ra44443039Step2() {
	__ractx.v2 = []reflect.Type{reflect.TypeOf(Capability{}), reflect.TypeOf(Options{}), reflect.TypeOf(Scope{})}
}
func (__ractx *_ra44443039Ctx) _ra44443039RangeValue4() {
	__ractx.t8 = __ractx.v2
}
func (__ractx *_ra44443039Ctx) _ra44443039Init7() {
	__ractx.v4 = 0
}
func (__ractx *_ra44443039Ctx) _ra44443039Cond8() bool {
	return __ractx.v4 < __ractx.v3.NumField()
}
func (__ractx *_ra44443039Ctx) _ra44443039Step10() {
	__ractx.v5 = strings.ToLower(__ractx.v3.Field(__ractx.v4).Name)
}
func (__ractx *_ra44443039Ctx) _ra44443039RangeValue12() {
	__ractx.t9 = __ractx.v1
}
func (__ractx *_ra44443039Ctx) _ra44443039Cond15() bool {
	return strings.Contains(__ractx.v5, __ractx.v6)
}
func (__ractx *_ra44443039Ctx) _ra44443039Step17() {
	__ractx.v0.Fatalf("%s contains credential field %q", __ractx.v3.Name(), __ractx.v3.Field(__ractx.v4).Name)
}
func (__ractx *_ra44443039Ctx) _ra44443039Then16() {
	__ractx._ra44443039Step17()
}
func (__ractx *_ra44443039Ctx) _ra44443039If14() {
	if __ractx._ra44443039Cond15() {
		__ractx._ra44443039Then16()
	}
}
func (__ractx *_ra44443039Ctx) _ra44443039Loop13() {
	__ractx._ra44443039If14()
}
func (__ractx *_ra44443039Ctx) _ra44443039Range11() {
	__ractx._ra44443039RangeValue12()
	for _, __ractx.v6 = range __ractx.t9 {
		if _ra44443039RunLoop(3, func() {
			__ractx._ra44443039Loop13()
		}) {
			return
		}
	}
}
