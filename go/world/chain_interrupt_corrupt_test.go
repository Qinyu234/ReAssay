package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestInterruptMarkerCorrupt(t *testing.T) {
	__ractx := &_ra6d0e3a72Ctx{v0: t}
	defer func() {
		value := recover()
		_ra6d0e3a72RecoverReturn(value)
	}()
	defer func() {
		_ra6d0e3a72RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6d0e3a72Ctx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     *Chain
	v4     string
	v5     error
	v6     bool
	v7     error
	defers []func()
}

func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Step1() {
	__ractx.v1, __ractx.v2 = Open(__ractx.v0.TempDir())
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Step5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Then4() {
	__ractx._ra6d0e3a72Step5()
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72If2() {
	if __ractx._ra6d0e3a72Cond3() {
		__ractx._ra6d0e3a72Then4()
	}
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Step6() {
	__ractx.v3, __ractx.v2 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Cond8() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Step10() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Then9() {
	__ractx._ra6d0e3a72Step10()
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72If7() {
	if __ractx._ra6d0e3a72Cond8() {
		__ractx._ra6d0e3a72Then9()
	}
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Step11() {
	__ractx.v4 = filepath.Join(filepath.Dir(__ractx.v3.Path()), "pending.json")
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Cond13() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72IfInit14() {
	__ractx.v5 = os.WriteFile(__ractx.v4, []byte("{broken"), 0o644)
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Step16() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Then15() {
	__ractx._ra6d0e3a72Step16()
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72If12() {
	__ractx._ra6d0e3a72IfInit14()
	if __ractx._ra6d0e3a72Cond13() {
		__ractx._ra6d0e3a72Then15()
	}
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72Cond18() bool {
	return __ractx.v7 == nil || __ractx.v6
}
func (__ractx *_ra6d0e3a72Ctx) _ra6d0e3a72IfInit19() {
	_, __ractx.v6, __ractx.v7 = __ractx.v3.Interrupted()
}
