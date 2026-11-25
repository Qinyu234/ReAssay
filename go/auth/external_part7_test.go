package auth_test

import (
	"reassay/auth"
	"reflect"
)

func (__ractx *_ra89f6012bCtx) _ra89f6012bIf2() {
	if __ractx._ra89f6012bCond3() {
		__ractx._ra89f6012bThen4()
	}
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bInit7() {
	__ractx.v2 = 0
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bCond8() bool {
	return __ractx.v2 < __ractx.v1.NumField()
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bStep10() {
	__ractx.v3 = __ractx.v1.Field(__ractx.v2)
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bCond12() bool {
	return __ractx.v3.PkgPath == ""
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bStep14() {
	__ractx.v0.Errorf("Rights.%s is visible outside the package; it must be unexported", __ractx.v3.Name)
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bThen13() {
	__ractx._ra89f6012bStep14()
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bIf11() {
	if __ractx._ra89f6012bCond12() {
		__ractx._ra89f6012bThen13()
	}
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bLoop9() {
	__ractx._ra89f6012bStep10()
	__ractx._ra89f6012bIf11()
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bPost15() {
	__ractx.v2++
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bFor6() {
	__ractx._ra89f6012bInit7()
	for __ractx._ra89f6012bCond8() {
		if _ra89f6012bRunLoop(1, func() {
			__ractx._ra89f6012bLoop9()
		}) {
			return
		}
		__ractx._ra89f6012bPost15()
	}
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bStep16() {
	__ractx.v4 = reflect.TypeOf(auth.Options{})
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bCond18() bool {
	return __ractx.v4.NumField() == 0
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bStep20() {
	__ractx.v0.Fatal("Options must not be empty")
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bThen19() {
	__ractx._ra89f6012bStep20()
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bIf17() {
	if __ractx._ra89f6012bCond18() {
		__ractx._ra89f6012bThen19()
	}
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bInit22() {
	__ractx.v5 = 0
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bCond23() bool {
	return __ractx.v5 < __ractx.v4.NumField()
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bCond26() bool {
	return __ractx.v4.Field(__ractx.v5).PkgPath != ""
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bStep28() {
	__ractx.v0.Errorf("Options.%s should be exported so users can construct grants", __ractx.v4.Field(__ractx.v5).Name)
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bThen27() {
	__ractx._ra89f6012bStep28()
}
func (__ractx *_ra89f6012bCtx) _ra89f6012bIf25() {
	if __ractx._ra89f6012bCond26() {
		__ractx._ra89f6012bThen27()
	}
}
