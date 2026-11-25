package world

import (
	"errors"
	"testing"
)

func TestMvRefusesExistingTarget(t *testing.T) {
	__ractx := &_ra93e49adbCtx{v0: t}
	defer func() {
		value := recover()
		_ra93e49adbRecoverReturn(value)
	}()
	defer func() {
		_ra93e49adbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra93e49adbCtx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     error
	defers []func()
}

func (__ractx *_ra93e49adbCtx) _ra93e49adbStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbIfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("a.txt", []byte("a"))
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbThen5() {
	__ractx._ra93e49adbStep6()
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbIf2() {
	__ractx._ra93e49adbIfInit4()
	if __ractx._ra93e49adbCond3() {
		__ractx._ra93e49adbThen5()
	}
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbIfInit9() {
	__ractx.v3 = __ractx.v1.WriteBytes("b.txt", []byte("b"))
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbStep11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbThen10() {
	__ractx._ra93e49adbStep11()
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbIf7() {
	__ractx._ra93e49adbIfInit9()
	if __ractx._ra93e49adbCond8() {
		__ractx._ra93e49adbThen10()
	}
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbCond13() bool {
	return !errors.Is(__ractx.v4, ErrRenameTargetExists)
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbIfInit14() {
	__ractx.v4 = __ractx.v1.Rename("a.txt", "b.txt")
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbStep16() {
	__ractx.v0.Fatalf("mv onto existing target = %v, want ErrRenameTargetExists", __ractx.v4)
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbThen15() {
	__ractx._ra93e49adbStep16()
}
func (__ractx *_ra93e49adbCtx) _ra93e49adbIf12() {
	__ractx._ra93e49adbIfInit14()
	if __ractx._ra93e49adbCond13() {
		__ractx._ra93e49adbThen15()
	}
}
func (__ractx *_ra93e49adbCtx) execute() {
	__ractx._ra93e49adbStep1()
	__ractx._ra93e49adbIf2()
	__ractx._ra93e49adbIf7()
	__ractx._ra93e49adbIf12()
}

var _ra93e49adbReturn = &struct{}{}
