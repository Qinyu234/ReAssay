package world

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func assertStateJunctionsRejected(t *testing.T, outside string) {
	__ractx := &_ra5bc24b09Ctx{v0: t, v1: outside}
	defer func() {
		value := recover()
		_ra5bc24b09RecoverReturn(value)
	}()
	defer func() {
		_ra5bc24b09RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5bc24b09Ctx struct {
	v0     *testing.T
	v1     string
	v2     string
	v3     string
	v4     []byte
	v5     error
	v6     error
	v7     string
	v8     error
	v9     string
	v10    []byte
	v11    error
	v12    error
	defers []func()
}

func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Step1() {
	__ractx.v0.Helper()
	__ractx.v2 = __ractx.v0.TempDir()
	__ractx.v3 = filepath.Join(__ractx.v2, StateDir)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Cond3() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09IfInit4() {
	__ractx.v4, __ractx.v5 = exec.Command("cmd", "/c", "mklink", "/J", __ractx.v3, __ractx.v1).CombinedOutput()
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Step6() {
	__ractx.v0.Skipf("cannot create state junction: %v: %s", __ractx.v5, __ractx.v4)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Then5() {
	__ractx._ra5bc24b09Step6()
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09If2() {
	__ractx._ra5bc24b09IfInit4()
	if __ractx._ra5bc24b09Cond3() {
		__ractx._ra5bc24b09Then5()
	}
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Cond8() bool {
	return !errors.Is(__ractx.v6, ErrEscapes)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09IfInit9() {
	_, __ractx.v6 = Open(__ractx.v2)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Step11() {
	__ractx.v0.Fatalf("Open with junction %s = %v, want ErrEscapes", StateDir, __ractx.v6)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Then10() {
	__ractx._ra5bc24b09Step11()
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09If7() {
	__ractx._ra5bc24b09IfInit9()
	if __ractx._ra5bc24b09Cond8() {
		__ractx._ra5bc24b09Then10()
	}
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Step12() {
	__ractx.v7 = __ractx.v0.TempDir()
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Cond14() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09IfInit15() {
	__ractx.v8 = os.MkdirAll(filepath.Join(__ractx.v7, StateDir), 0o755)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Step17() {
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Then16() {
	__ractx._ra5bc24b09Step17()
}
