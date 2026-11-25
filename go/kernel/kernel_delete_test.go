package kernel

import (
	"reassay/world"
	"testing"
)

func TestDeleteFileHidesAndRecovers(t *testing.T) {
	__ractx := &_ra4330907fCtx{v0: t}
	defer func() {
		value := recover()
		_ra4330907fRecoverReturn(value)
	}()
	defer func() {
		_ra4330907fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra4330907fCtx struct {
	v0     *testing.T
	v1     *K
	v2     error
	v3     Receipt
	v4     error
	v5     bool
	v6     error
	v7     []world.Record
	v8     world.Pair
	v9     error
	v10    string
	defers []func()
}

func (__ractx *_ra4330907fCtx) _ra4330907fStep1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_ra4330907fCtx) _ra4330907fCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_ra4330907fCtx) _ra4330907fIfInit4() {
	_, __ractx.v2 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("hello"), "")
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_ra4330907fCtx) _ra4330907fThen5() {
	__ractx._ra4330907fStep6()
}
func (__ractx *_ra4330907fCtx) _ra4330907fIf2() {
	__ractx._ra4330907fIfInit4()
	if __ractx._ra4330907fCond3() {
		__ractx._ra4330907fThen5()
	}
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep7() {
	__ractx.v3, __ractx.v4 = __ractx.v1.DeleteFile(Meta{Actor: ActorHuman}, "a.txt")
}
func (__ractx *_ra4330907fCtx) _ra4330907fCond9() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep11() {
	__ractx.v0.Fatalf("DeleteFile: %v", __ractx.v4)
}
func (__ractx *_ra4330907fCtx) _ra4330907fThen10() {
	__ractx._ra4330907fStep11()
}
func (__ractx *_ra4330907fCtx) _ra4330907fIf8() {
	if __ractx._ra4330907fCond9() {
		__ractx._ra4330907fThen10()
	}
}
func (__ractx *_ra4330907fCtx) _ra4330907fCond13() bool {
	return __ractx.v3.Seq != 2 || __ractx.v3.Hash == ""
}
func (__ractx *_ra4330907fCtx) _ra4330907fStep15() {
	__ractx.v0.Fatalf("incomplete receipt: %+v", __ractx.v3)
}
func (__ractx *_ra4330907fCtx) _ra4330907fThen14() {
	__ractx._ra4330907fStep15()
}
func (__ractx *_ra4330907fCtx) _ra4330907fIf12() {
	if __ractx._ra4330907fCond13() {
		__ractx._ra4330907fThen14()
	}
}
func (__ractx *_ra4330907fCtx) _ra4330907fCond17() bool {
	return __ractx.v6 != nil || __ractx.v5
}
func (__ractx *_ra4330907fCtx) _ra4330907fIfInit18() {
	__ractx.v5, __ractx.v6 = __ractx.v1.World().ExistsFile("a.txt")
}
