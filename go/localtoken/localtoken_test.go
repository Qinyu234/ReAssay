package localtoken_test

import (
	"os"
	"path/filepath"
	"reassay/localtoken"
	"runtime"
	"testing"
)

func TestEnsureCreatesAndReuses(t *testing.T) {
	__ractx := &_ra780e8cb7Ctx{v0: t}
	defer func() {
		value := recover()
		_ra780e8cb7RecoverReturn(value)
	}()
	defer func() {
		_ra780e8cb7RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra780e8cb7Ctx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     error
	v4     os.FileInfo
	v5     string
	defers []func()
}

func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Step1() {
	__ractx.v1 = __ractx.v0.TempDir()
	__ractx.v2, __ractx.v3 = localtoken.Ensure(__ractx.v1)
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Step5() {
	__ractx.v0.Fatalf("generate token: %v", __ractx.v3)
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Then4() {
	__ractx._ra780e8cb7Step5()
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7If2() {
	if __ractx._ra780e8cb7Cond3() {
		__ractx._ra780e8cb7Then4()
	}
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Cond7() bool {
	return len(__ractx.v2) != 64
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Step9() {
	__ractx.v0.Fatalf("token length %d, want 64 hex characters", len(__ractx.v2))
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Then8() {
	__ractx._ra780e8cb7Step9()
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7If6() {
	if __ractx._ra780e8cb7Cond7() {
		__ractx._ra780e8cb7Then8()
	}
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Step10() {
	__ractx.v4, __ractx.v3 = os.Stat(filepath.Join(__ractx.v1, "token"))
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Cond12() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Step14() {
	__ractx.v0.Fatalf("stat token file: %v", __ractx.v3)
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Then13() {
	__ractx._ra780e8cb7Step14()
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7If11() {
	if __ractx._ra780e8cb7Cond12() {
		__ractx._ra780e8cb7Then13()
	}
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Cond16() bool {
	return runtime.GOOS != "windows" && __ractx.v4.Mode().Perm()&0o077 != 0
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Step18() {
	__ractx.v0.Fatalf("token permissions %o, want owner-only read/write", __ractx.v4.Mode().Perm())
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7Then17() {
	__ractx._ra780e8cb7Step18()
}
func (__ractx *_ra780e8cb7Ctx) _ra780e8cb7If15() {
	if __ractx._ra780e8cb7Cond16() {
		__ractx._ra780e8cb7Then17()
	}
}
