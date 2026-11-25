package executor

import (
	"path/filepath"
	"reassay/bash"
	"testing"
)

func TestResolveMountDefaults(t *testing.T) {
	__ractx := &_ra529a0586Ctx{v0: t}
	defer func() {
		value := recover()
		_ra529a0586RecoverReturn(value)
	}()
	defer func() {
		_ra529a0586RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra529a0586Ctx struct {
	v0     *testing.T
	v1     string
	v2     bash.Mount
	v3     error
	v4     string
	defers []func()
}

func (__ractx *_ra529a0586Ctx) _ra529a0586Step1() {
	__ractx.v1 = __ractx.v0.TempDir()
	__ractx.v2, __ractx.v3 = resolveMount("", "", __ractx.v1)
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Step5() {
	__ractx.v0.Fatalf("resolve default mount: %v", __ractx.v3)
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Then4() {
	__ractx._ra529a0586Step5()
}
func (__ractx *_ra529a0586Ctx) _ra529a0586If2() {
	if __ractx._ra529a0586Cond3() {
		__ractx._ra529a0586Then4()
	}
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Step6() {
	__ractx.v4, __ractx.v3 = filepath.Abs(__ractx.v1)
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Step10() {
	__ractx.v0.Fatalf("get absolute path: %v", __ractx.v3)
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Then9() {
	__ractx._ra529a0586Step10()
}
func (__ractx *_ra529a0586Ctx) _ra529a0586If7() {
	if __ractx._ra529a0586Cond8() {
		__ractx._ra529a0586Then9()
	}
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Cond12() bool {
	return __ractx.v2.Project != filepath.Base(__ractx.v4)
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Step14() {
	__ractx.v0.Fatalf("default project = %q, want %q", __ractx.v2.Project, filepath.Base(__ractx.v4))
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Then13() {
	__ractx._ra529a0586Step14()
}
func (__ractx *_ra529a0586Ctx) _ra529a0586If11() {
	if __ractx._ra529a0586Cond12() {
		__ractx._ra529a0586Then13()
	}
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Cond16() bool {
	return __ractx.v2.Owner != defaultOwner()
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Step18() {
	__ractx.v0.Fatalf("default owner = %q, want %q", __ractx.v2.Owner, defaultOwner())
}
func (__ractx *_ra529a0586Ctx) _ra529a0586Then17() {
	__ractx._ra529a0586Step18()
}
func (__ractx *_ra529a0586Ctx) _ra529a0586If15() {
	if __ractx._ra529a0586Cond16() {
		__ractx._ra529a0586Then17()
	}
}
