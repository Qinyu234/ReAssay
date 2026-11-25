package world

import (
	"strings"
	"testing"
)

func TestVerifyRejectsEditedHashField(t *testing.T) {
	__ractx := &_ra1414ba18Ctx{v0: t}
	defer func() {
		value := recover()
		_ra1414ba18RecoverReturn(value)
	}()
	defer func() {
		_ra1414ba18RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1414ba18Ctx struct {
	v0     *testing.T
	v1     *World
	v2     *Chain
	v3     error
	v4     []Record
	v5     error
	defers []func()
}

func (__ractx *_ra1414ba18Ctx) _ra1414ba18Step1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1.State())
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Step5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Then4() {
	__ractx._ra1414ba18Step5()
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18If2() {
	if __ractx._ra1414ba18Cond3() {
		__ractx._ra1414ba18Then4()
	}
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Step6() {
	appendWrite(__ractx.v0, __ractx.v1, __ractx.v2, "a.txt", "a", "g1")
	__ractx.v4, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Step10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Then9() {
	__ractx._ra1414ba18Step10()
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18If7() {
	if __ractx._ra1414ba18Cond8() {
		__ractx._ra1414ba18Then9()
	}
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Step11() {
	__ractx.v4[0].Hash = strings.Repeat("0", 64)
	rewriteChain(__ractx.v0, __ractx.v2, __ractx.v4)
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Cond13() bool {
	return __ractx.v5 == nil
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18IfInit14() {
	__ractx.v5 = __ractx.v2.Verify()
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Step16() {
	__ractx.v0.Fatal("verify accepted a record with an edited hash")
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18Then15() {
	__ractx._ra1414ba18Step16()
}
func (__ractx *_ra1414ba18Ctx) _ra1414ba18If12() {
	__ractx._ra1414ba18IfInit14()
	if __ractx._ra1414ba18Cond13() {
		__ractx._ra1414ba18Then15()
	}
}
