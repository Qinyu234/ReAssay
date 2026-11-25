package kernel

import (
	"errors"
	"reassay/world"
	"testing"
)

func TestRenameFileRejectsDirectoryTarget(t *testing.T) {
	__ractx := &_raacda79eaCtx{v0: t}
	defer func() {
		value := recover()
		_raacda79eaRecoverReturn(value)
	}()
	defer func() {
		_raacda79eaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raacda79eaCtx struct {
	v0     *testing.T
	v1     *K
	v2     error
	v3     error
	v4     error
	v5     string
	defers []func()
}

func (__ractx *_raacda79eaCtx) _raacda79eaStep1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_raacda79eaCtx) _raacda79eaCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raacda79eaCtx) _raacda79eaIfInit4() {
	_, __ractx.v2 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("hello"), "")
}
func (__ractx *_raacda79eaCtx) _raacda79eaStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raacda79eaCtx) _raacda79eaThen5() {
	__ractx._raacda79eaStep6()
}
func (__ractx *_raacda79eaCtx) _raacda79eaIf2() {
	__ractx._raacda79eaIfInit4()
	if __ractx._raacda79eaCond3() {
		__ractx._raacda79eaThen5()
	}
}
func (__ractx *_raacda79eaCtx) _raacda79eaCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raacda79eaCtx) _raacda79eaIfInit9() {
	_, __ractx.v3 = __ractx.v1.Apply(Meta{Actor: ActorHuman}, []world.Op{{Kind: world.KindMkdir, Path: "dir"}})
}
func (__ractx *_raacda79eaCtx) _raacda79eaStep11() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raacda79eaCtx) _raacda79eaThen10() {
	__ractx._raacda79eaStep11()
}
func (__ractx *_raacda79eaCtx) _raacda79eaIf7() {
	__ractx._raacda79eaIfInit9()
	if __ractx._raacda79eaCond8() {
		__ractx._raacda79eaThen10()
	}
}
func (__ractx *_raacda79eaCtx) _raacda79eaCond13() bool {
	return !errors.Is(__ractx.v4, ErrTargetExists)
}
func (__ractx *_raacda79eaCtx) _raacda79eaIfInit14() {
	_, __ractx.v4 = __ractx.v1.RenameFile(Meta{Actor: ActorHuman}, "a.txt", "dir")
}
func (__ractx *_raacda79eaCtx) _raacda79eaStep16() {
	__ractx.v0.Fatalf("a directory target should be rejected, got %v", __ractx.v4)
}
func (__ractx *_raacda79eaCtx) _raacda79eaThen15() {
	__ractx._raacda79eaStep16()
}
func (__ractx *_raacda79eaCtx) _raacda79eaIf12() {
	__ractx._raacda79eaIfInit14()
	if __ractx._raacda79eaCond13() {
		__ractx._raacda79eaThen15()
	}
}
func (__ractx *_raacda79eaCtx) _raacda79eaCond18() bool {
	return __ractx.v5 != "hello"
}
func (__ractx *_raacda79eaCtx) _raacda79eaIfInit19() {
	__ractx.v5 = mustRead(__ractx.v0, __ractx.v1, "a.txt")
}
