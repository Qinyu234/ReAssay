package kernel

import (
	"reassay/world"
	"testing"
)

func openK(t *testing.T) *K {
	t.Helper()
	k, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return k
}
func TestApplyWritesAttributedRecord(t *testing.T) {
	__ractx := &_ra7bd21072Ctx{v0: t}
	defer func() {
		value := recover()
		_ra7bd21072RecoverReturn(value)
	}()
	defer func() {
		_ra7bd21072RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7bd21072Ctx struct {
	v0     *testing.T
	v1     *K
	v2     Receipt
	v3     error
	v4     string
	v5     []world.Record
	v6     world.Record
	v7     error
	defers []func()
}

func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step1() {
	__ractx.v1 = openK(__ractx.v0)
	__ractx.v2, __ractx.v3 = __ractx.v1.Apply(Meta{Actor: ActorHuman,
		Cmd: "echo hi > a.txt"}, []world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("hi\n")}})
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Cond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step5() {
	__ractx.v0.Fatalf("Apply: %v", __ractx.v3)
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Then4() {
	__ractx._ra7bd21072Step5()
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072If2() {
	if __ractx._ra7bd21072Cond3() {
		__ractx._ra7bd21072Then4()
	}
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Cond7() bool {
	return __ractx.v2.Seq != 1
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step9() {
	__ractx.v0.Fatalf("seq = %d, want 1", __ractx.v2.Seq)
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Then8() {
	__ractx._ra7bd21072Step9()
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072If6() {
	if __ractx._ra7bd21072Cond7() {
		__ractx._ra7bd21072Then8()
	}
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Cond11() bool {
	return __ractx.v2.Stamp == ""
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Step13() {
	__ractx.v0.Fatal("receipt has no logical stamp")
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Then12() {
	__ractx._ra7bd21072Step13()
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072If10() {
	if __ractx._ra7bd21072Cond11() {
		__ractx._ra7bd21072Then12()
	}
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072Cond15() bool {
	return __ractx.v4 != "hi\n"
}
func (__ractx *_ra7bd21072Ctx) _ra7bd21072IfInit16() {
	__ractx.v4 = mustRead(__ractx.v0, __ractx.v1, "a.txt")
}
