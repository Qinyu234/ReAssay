package filesystem

import (
	"context"
	"reassay/world"
	"testing"
)

func noInterrupt(t *testing.T, chain *world.Chain, what string) {
	t.Helper()
	if interrupt, ok, err := chain.Interrupted(); err != nil {
		t.Fatalf("%s: reading the marker failed: %v", what, err)
	} else if ok {
		t.Fatalf("%s: must not leave a marker, found %q", what, interrupt.Cmd)
	}
}
func TestWriteLeavesNoMarker(t *testing.T) {
	__ractx := &_rab2de1e08Ctx{v0: t}
	defer func() {
		value := recover()
		_rab2de1e08RecoverReturn(value)
	}()
	defer func() {
		_rab2de1e08RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rab2de1e08Ctx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     Reply
	v4     Reply
	v5     Reply
	defers []func()
}

func (__ractx *_rab2de1e08Ctx) _rab2de1e08Step1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, nil)
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Cond3() bool {
	return __ractx.v3.Err != nil
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08IfInit4() {
	__ractx.v3 = __ractx.v1.Write(context.Background(), "a.txt", "hello", "")
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Step6() {
	__ractx.v0.Fatalf("write: %v", __ractx.v3.Err)
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Then5() {
	__ractx._rab2de1e08Step6()
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08If2() {
	__ractx._rab2de1e08IfInit4()
	if __ractx._rab2de1e08Cond3() {
		__ractx._rab2de1e08Then5()
	}
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Step7() {
	noInterrupt(__ractx.v0, __ractx.v2, "write succeeded")
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Cond9() bool {
	return __ractx.v4.Err == nil
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08IfInit10() {
	__ractx.v4 = __ractx.v1.Edit(context.Background(), "a.txt", "missing text", "x", "")
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Step12() {
	__ractx.v0.Fatal("edit should refuse because old text is not found")
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Then11() {
	__ractx._rab2de1e08Step12()
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08If8() {
	__ractx._rab2de1e08IfInit10()
	if __ractx._rab2de1e08Cond9() {
		__ractx._rab2de1e08Then11()
	}
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Step13() {
	noInterrupt(__ractx.v0, __ractx.v2, "edit denied")
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Cond15() bool {
	return __ractx.v5.Err != nil
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08IfInit16() {
	__ractx.v5 = __ractx.v1.Edit(context.Background(), "a.txt", "hello", "world", "")
}
func (__ractx *_rab2de1e08Ctx) _rab2de1e08Step18() {
	__ractx.v0.Fatalf("edit: %v", __ractx.v5.Err)
}
