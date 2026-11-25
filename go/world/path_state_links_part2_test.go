package world

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
)

func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09If13() {
	__ractx._ra5bc24b09IfInit15()
	if __ractx._ra5bc24b09Cond14() {
		__ractx._ra5bc24b09Then16()
	}
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Step18() {
	__ractx.v9 = filepath.Join(__ractx.v7, StateDir, "hidden")
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Cond20() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09IfInit21() {
	__ractx.v10, __ractx.v11 = exec.Command("cmd", "/c", "mklink", "/J", __ractx.v9, __ractx.v1).CombinedOutput()
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Step23() {
	__ractx.v0.Skipf("cannot create hidden junction: %v: %s", __ractx.v11, __ractx.v10)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Then22() {
	__ractx._ra5bc24b09Step23()
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09If19() {
	__ractx._ra5bc24b09IfInit21()
	if __ractx._ra5bc24b09Cond20() {
		__ractx._ra5bc24b09Then22()
	}
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Cond25() bool {
	return !errors.Is(__ractx.v12, ErrEscapes)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09IfInit26() {
	_, __ractx.v12 = Open(__ractx.v7)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Step28() {
	__ractx.v0.Fatalf("Open with junction %s/hidden = %v, want ErrEscapes", StateDir, __ractx.v12)
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09Then27() {
	__ractx._ra5bc24b09Step28()
}
func (__ractx *_ra5bc24b09Ctx) _ra5bc24b09If24() {
	__ractx._ra5bc24b09IfInit26()
	if __ractx._ra5bc24b09Cond25() {
		__ractx._ra5bc24b09Then27()
	}
}
func (__ractx *_ra5bc24b09Ctx) execute() {
	__ractx._ra5bc24b09Step1()
	__ractx._ra5bc24b09If2()
	{
		deferFn := os.Remove
		var deferArg0 string = __ractx.v3
		__ractx.defers = append(__ractx.defers, func() {
			deferFn(deferArg0)
		})
	}
	__ractx._ra5bc24b09If7()
	__ractx._ra5bc24b09Step12()
	__ractx._ra5bc24b09If13()
	__ractx._ra5bc24b09Step18()
	__ractx._ra5bc24b09If19()
	{
		deferFn := os.Remove
		var deferArg0 string = __ractx.v9
		__ractx.defers = append(__ractx.defers, func() {
			deferFn(deferArg0)
		})
	}
	__ractx._ra5bc24b09If24()
}

var _ra5bc24b09Return = &struct{}{}

type _ra5bc24b09Loop struct {
	id        int
	breakLoop bool
}

func _ra5bc24b09RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra5bc24b09RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra5bc24b09Return {
		panic(value)
	}
}
