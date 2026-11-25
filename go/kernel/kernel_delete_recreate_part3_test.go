package kernel

import (
	"errors"
	"io/fs"
	"reassay/world"
	"testing"
)

func TestDeleteFileRejectsMissingAndDirectory(t *testing.T) {
	__ractx := &_rab7ed82f2Ctx{v0: t}
	defer func() {
		value := recover()
		_rab7ed82f2RecoverReturn(value)
	}()
	defer func() {
		_rab7ed82f2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab7ed82f2Ctx struct {
	v0     *testing.T
	v1     *K
	v2     error
	v3     error
	v4     error
	defers []func()
}

func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2Step1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2Cond3() bool {
	return !errors.Is(__ractx.v2, fs.ErrNotExist)
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2IfInit4() {
	_, __ractx.v2 = __ractx.v1.DeleteFile(Meta{Actor: ActorHuman}, "missing.txt")
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2Step6() {
	__ractx.v0.Fatalf("a missing file should report not-exist, got %v", __ractx.v2)
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2Then5() {
	__ractx._rab7ed82f2Step6()
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2If2() {
	__ractx._rab7ed82f2IfInit4()
	if __ractx._rab7ed82f2Cond3() {
		__ractx._rab7ed82f2Then5()
	}
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2Cond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2IfInit9() {
	_, __ractx.v3 = __ractx.v1.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindMkdir, Path: "dir"}})
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2Step11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2Then10() {
	__ractx._rab7ed82f2Step11()
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2If7() {
	__ractx._rab7ed82f2IfInit9()
	if __ractx._rab7ed82f2Cond8() {
		__ractx._rab7ed82f2Then10()
	}
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2Cond13() bool {
	return !errors.Is(__ractx.v4, world.ErrNotRegular)
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2IfInit14() {
	_, __ractx.v4 = __ractx.v1.DeleteFile(Meta{Actor: ActorHuman}, "dir")
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2Step16() {
	__ractx.v0.Fatalf("a directory should be rejected, got %v", __ractx.v4)
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2Then15() {
	__ractx._rab7ed82f2Step16()
}
func (__ractx *_rab7ed82f2Ctx) _rab7ed82f2If12() {
	__ractx._rab7ed82f2IfInit14()
	if __ractx._rab7ed82f2Cond13() {
		__ractx._rab7ed82f2Then15()
	}
}
func (__ractx *_rab7ed82f2Ctx) execute() {
	__ractx._rab7ed82f2Step1()
	__ractx._rab7ed82f2If2()
	__ractx._rab7ed82f2If7()
	__ractx._rab7ed82f2If12()
}

var _rab7ed82f2Return = &struct{}{}
