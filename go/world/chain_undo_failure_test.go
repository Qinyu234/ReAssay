package world

import (
	"os"
	"path/filepath"
	"testing"
)

func TestUndoNLeavesEverythingUntouchedWhenLaterInverseIsNotApplicable(t *testing.T) {
	__ractx := &_ra5395a9a0Ctx{v0: t}
	defer func() {
		value := recover()
		_ra5395a9a0RecoverReturn(value)
	}()
	defer func() {
		_ra5395a9a0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5395a9a0Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     error
	v5     map[string][]byte
	v6     []Record
	v7     error
	v8     map[string][]byte
	v9     []Record
	defers []func()
}

func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Then4() {
	__ractx._ra5395a9a0Step5()
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0If2() {
	if __ractx._ra5395a9a0Cond3() {
		__ractx._ra5395a9a0Then4()
	}
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step6() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "c.txt", "c", "g1")
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "d.txt", "d", "g1")
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Cond8() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0IfInit9() {
	__ractx.v4 = os.Remove(filepath.Join(__ractx.v1.Root(), "c.txt"))
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step11() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Then10() {
	__ractx._ra5395a9a0Step11()
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0If7() {
	__ractx._ra5395a9a0IfInit9()
	if __ractx._ra5395a9a0Cond8() {
		__ractx._ra5395a9a0Then10()
	}
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step12() {
	__ractx.v5, __ractx.v3 = __ractx.v1.snapshot()
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Cond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step16() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Then15() {
	__ractx._ra5395a9a0Step16()
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0If13() {
	if __ractx._ra5395a9a0Cond14() {
		__ractx._ra5395a9a0Then15()
	}
}
func (__ractx *_ra5395a9a0Ctx) _ra5395a9a0Step17() {
	__ractx.v6, __ractx.v3 = __ractx.v2.Records()
}
