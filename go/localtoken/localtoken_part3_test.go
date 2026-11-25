package localtoken_test

import (
	"os"
	"path/filepath"
	"reassay/localtoken"
	"strings"
	"testing"
)

func _ra780e8cb7Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEnsureRegeneratesWhenEmpty(t *testing.T) {
	__ractx := &_rabe4706b4Ctx{v0: t}
	defer func() {
		value := recover()
		_rabe4706b4RecoverReturn(value)
	}()
	defer func() {
		_rabe4706b4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rabe4706b4Ctx struct {
	v0     *testing.T
	v1     string
	v2     error
	v3     string
	v4     error
	defers []func()
}

func (__ractx *_rabe4706b4Ctx) _rabe4706b4Step1() {
	__ractx.v1 = __ractx.v0.TempDir()
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4IfInit4() {
	__ractx.v2 = os.WriteFile(filepath.Join(__ractx.v1, "token"), []byte("  \n"), 0o600)
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4Step6() {
	__ractx.v0.Fatalf("create empty token: %v", __ractx.v2)
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4Then5() {
	__ractx._rabe4706b4Step6()
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4If2() {
	__ractx._rabe4706b4IfInit4()
	if __ractx._rabe4706b4Cond3() {
		__ractx._rabe4706b4Then5()
	}
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4Step7() {
	__ractx.v3, __ractx.v4 = localtoken.Ensure(__ractx.v1)
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4Cond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4Step11() {
	__ractx.v0.Fatalf("generate token: %v", __ractx.v4)
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4Then10() {
	__ractx._rabe4706b4Step11()
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4If8() {
	if __ractx._rabe4706b4Cond9() {
		__ractx._rabe4706b4Then10()
	}
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4Cond13() bool {
	return strings.TrimSpace(__ractx.v3) == ""
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4Step15() {
	__ractx.v0.Fatal("the empty file was treated as a token")
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4Then14() {
	__ractx._rabe4706b4Step15()
}
func (__ractx *_rabe4706b4Ctx) _rabe4706b4If12() {
	if __ractx._rabe4706b4Cond13() {
		__ractx._rabe4706b4Then14()
	}
}
func (__ractx *_rabe4706b4Ctx) execute() {
	__ractx._rabe4706b4Step1()
	__ractx._rabe4706b4If2()
	__ractx._rabe4706b4Step7()
	__ractx._rabe4706b4If8()
	__ractx._rabe4706b4If12()
}
