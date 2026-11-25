package bash

import "reflect"

func (__ractx *_rac0934763Ctx) _rac0934763Cond12() bool {
	return !reflect.DeepEqual(__ractx.v3, __ractx.v6)
}
func (__ractx *_rac0934763Ctx) _rac0934763IfInit13() {
	__ractx.v6 = []string{"go", "vet", "./..."}
}
func (__ractx *_rac0934763Ctx) _rac0934763Step15() {
	__ractx.v0.Fatalf("args = %v", __ractx.v3)
}
func (__ractx *_rac0934763Ctx) _rac0934763Then14() {
	__ractx._rac0934763Step15()
}
func (__ractx *_rac0934763Ctx) _rac0934763If11() {
	__ractx._rac0934763IfInit13()
	if __ractx._rac0934763Cond12() {
		__ractx._rac0934763Then14()
	}
}
func (__ractx *_rac0934763Ctx) _rac0934763Cond17() bool {
	return !reflect.DeepEqual(__ractx.v4, __ractx.v7)
}
func (__ractx *_rac0934763Ctx) _rac0934763IfInit18() {
	__ractx.v7 = []string{"GOCACHE=/tmp/c"}
}
func (__ractx *_rac0934763Ctx) _rac0934763Step20() {
	__ractx.v0.Fatalf("env = %v", __ractx.v4)
}
func (__ractx *_rac0934763Ctx) _rac0934763Then19() {
	__ractx._rac0934763Step20()
}
func (__ractx *_rac0934763Ctx) _rac0934763If16() {
	__ractx._rac0934763IfInit18()
	if __ractx._rac0934763Cond17() {
		__ractx._rac0934763Then19()
	}
}
func (__ractx *_rac0934763Ctx) _rac0934763RangeValue22() {
	__ractx.t13 = []string{"FOO=bar echo hi", "=x go run .", "1BAD=x go run ."}
}
func (__ractx *_rac0934763Ctx) _rac0934763Step24() {
	__ractx.v9, __ractx.v10 = Split(__ractx.v8)
}
func (__ractx *_rac0934763Ctx) _rac0934763Cond26() bool {
	return __ractx.v10 != nil
}
func (__ractx *_rac0934763Ctx) _rac0934763Step28() {
	__ractx.v0.Fatalf("Split(%q): %v", __ractx.v8, __ractx.v10)
}
func (__ractx *_rac0934763Ctx) _rac0934763Then27() {
	__ractx._rac0934763Step28()
}
func (__ractx *_rac0934763Ctx) _rac0934763If25() {
	if __ractx._rac0934763Cond26() {
		__ractx._rac0934763Then27()
	}
}
func (__ractx *_rac0934763Ctx) _rac0934763Cond30() bool {
	return __ractx.v11
}
func (__ractx *_rac0934763Ctx) _rac0934763IfInit31() {
	_, _, __ractx.v11 = externalArgs(__ractx.v9)
}
func (__ractx *_rac0934763Ctx) _rac0934763Step33() {
	__ractx.v0.Errorf("%q was treated as an external program with env", __ractx.v8)
}
func (__ractx *_rac0934763Ctx) _rac0934763Then32() {
	__ractx._rac0934763Step33()
}
func (__ractx *_rac0934763Ctx) _rac0934763If29() {
	__ractx._rac0934763IfInit31()
	if __ractx._rac0934763Cond30() {
		__ractx._rac0934763Then32()
	}
}
func (__ractx *_rac0934763Ctx) _rac0934763Loop23() {
	__ractx._rac0934763Step24()
	__ractx._rac0934763If25()
	__ractx._rac0934763If29()
}
