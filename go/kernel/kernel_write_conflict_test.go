package kernel

import (
	"errors"
	"reassay/world"
	"testing"
)

func TestWriteFileConflict(t *testing.T) {
	__ractx := &_racc6bee5dCtx{v0: t}
	defer func() {
		value := recover()
		_racc6bee5dRecoverReturn(value)
	}()
	defer func() {
		_racc6bee5dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _racc6bee5dCtx struct {
	v0     *testing.T
	v1     *K
	v2     error
	v3     error
	v4     error
	v5     string
	v6     error
	v7     []world.Record
	v8     error
	defers []func()
}

func (__ractx *_racc6bee5dCtx) _racc6bee5dStep1() {
	__ractx.v1 = openK(__ractx.v0)
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIfInit4() {
	_, __ractx.v2 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v1"), "")
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dStep6() {
	__ractx.v0.Fatalf("initial save: %v", __ractx.v2)
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dThen5() {
	__ractx._racc6bee5dStep6()
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIf2() {
	__ractx._racc6bee5dIfInit4()
	if __ractx._racc6bee5dCond3() {
		__ractx._racc6bee5dThen5()
	}
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dCond8() bool {
	return !errors.Is(__ractx.v3, ErrConflict)
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIfInit9() {
	_, __ractx.v3 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), "")
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dStep11() {
	__ractx.v0.Fatalf("an existing file with an empty base should conflict, got %v", __ractx.v3)
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dThen10() {
	__ractx._racc6bee5dStep11()
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIf7() {
	__ractx._racc6bee5dIfInit9()
	if __ractx._racc6bee5dCond8() {
		__ractx._racc6bee5dThen10()
	}
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dCond13() bool {
	return !errors.Is(__ractx.v4, ErrConflict)
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIfInit14() {
	_, __ractx.v4 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", []byte("v2"), Digest([]byte("stale")))
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dStep16() {
	__ractx.v0.Fatalf("a stale base should conflict, got %v", __ractx.v4)
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dThen15() {
	__ractx._racc6bee5dStep16()
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIf12() {
	__ractx._racc6bee5dIfInit14()
	if __ractx._racc6bee5dCond13() {
		__ractx._racc6bee5dThen15()
	}
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dCond18() bool {
	return __ractx.v5 != "v1"
}
func (__ractx *_racc6bee5dCtx) _racc6bee5dIfInit19() {
	__ractx.v5 = mustRead(__ractx.v0, __ractx.v1, "a.txt")
}
