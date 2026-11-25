package world

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func assertJunctionAccessRejected(t *testing.T, w *World, outside string) {
	__ractx := &_rae08637b1Ctx{v0: t, v1: w, v2: outside}
	defer func() {
		value := recover()
		_rae08637b1RecoverReturn(value)
	}()
	defer func() {
		_rae08637b1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rae08637b1Ctx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     error
	v4     string
	v5     []byte
	v6     error
	v7     os.FileInfo
	v8     error
	v9     error
	v10    error
	v11    error
	v12    error
	v13    bool
	v14    error
	defers []func()
}

func (__ractx *_rae08637b1Ctx) _rae08637b1Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rae08637b1Ctx) _rae08637b1IfInit4() {
	__ractx.v3 = os.WriteFile(filepath.Join(__ractx.v2, "secret.txt"), []byte("secret"), 0o644)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Then5() {
	__ractx._rae08637b1Step6()
}
func (__ractx *_rae08637b1Ctx) _rae08637b1If2() {
	__ractx._rae08637b1IfInit4()
	if __ractx._rae08637b1Cond3() {
		__ractx._rae08637b1Then5()
	}
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step7() {
	__ractx.v4 = filepath.Join(__ractx.v1.Root(), "link")
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rae08637b1Ctx) _rae08637b1IfInit10() {
	__ractx.v5, __ractx.v6 = exec.Command("cmd", "/c", "mklink", "/J", __ractx.v4, __ractx.v2).CombinedOutput()
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step12() {
	__ractx.v0.Skipf("cannot create junction: %v: %s", __ractx.v6, __ractx.v5)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Then11() {
	__ractx._rae08637b1Step12()
}
func (__ractx *_rae08637b1Ctx) _rae08637b1If8() {
	__ractx._rae08637b1IfInit10()
	if __ractx._rae08637b1Cond9() {
		__ractx._rae08637b1Then11()
	}
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step13() {
	__ractx.v7, __ractx.v8 = os.Lstat(__ractx.v4)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Cond15() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Step17() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_rae08637b1Ctx) _rae08637b1Then16() {
	__ractx._rae08637b1Step17()
}
