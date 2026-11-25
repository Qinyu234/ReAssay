package bash

import (
	"reassay/world"
	"testing"
)

func TestRedirectOutsideMountIsMissing(t *testing.T) {
	w := newNamespaceWorld(t, nil)
	mount := testMount()
	for _, script := range []string{"echo hi > /etc/x", "echo hi > /alice/x"} {
		_, _, _, err := runNamespace(t, w, mount, mount.Path(), script)
		wantNotExist(t, err)
	}
	if files, _ := w.List(); len(files) != 0 {
		t.Fatalf("world gained files: %v", files)
	}
}
func TestChainPathsStayWorldRelative(t *testing.T) {
	__ractx := &_rac7e6f74Ctx{v0: t}
	defer func() {
		value := recover()
		_rac7e6f74RecoverReturn(value)
	}()
	defer func() {
		_rac7e6f74RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rac7e6f74Ctx struct {
	v0     *testing.T
	v1     *world.World
	v2     error
	v3     Mount
	v4     *Script
	v5     error
	v6     string
	v7     []world.Pair
	v8     Atom
	v9     []world.Pair
	v10    string
	v11    error
	v12    string
	defers []func()
	t14    []Atom
}

func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0, nil)
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Cond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74IfInit4() {
	__ractx.v2 = __ractx.v1.CreateDir("d")
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Then5() {
	__ractx._rac7e6f74Step6()
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74If2() {
	__ractx._rac7e6f74IfInit4()
	if __ractx._rac7e6f74Cond3() {
		__ractx._rac7e6f74Then5()
	}
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step7() {
	__ractx.v3 = testMount()
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step8() {
	__ractx.v4, __ractx.v5 = ParseScript("cd d && echo x > b.txt")
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Cond10() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step12() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Then11() {
	__ractx._rac7e6f74Step12()
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74If9() {
	if __ractx._rac7e6f74Cond10() {
		__ractx._rac7e6f74Then11()
	}
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74Step13() {
	__ractx.v6 = __ractx.v3.Path()
}
func (__ractx *_rac7e6f74Ctx) _rac7e6f74RangeValue15() {
	__ractx.t14 = __ractx.v4.Atoms
}
