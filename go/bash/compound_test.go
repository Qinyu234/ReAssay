package bash

import "testing"

func parseAtoms(t *testing.T, script string) []Atom {
	t.Helper()
	parsed, err := ParseScript(script)
	if err != nil {
		t.Fatalf("ParseScript(%q): %v", script, err)
	}
	return parsed.Atoms
}
func TestSubshellParsesIntoAtomsPlusMarker(t *testing.T) {
	__ractx := &_ra149ec09aCtx{v0: t}
	defer func() {
		value := recover()
		_ra149ec09aRecoverReturn(value)
	}()
	defer func() {
		_ra149ec09aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra149ec09aCtx struct {
	v0     *testing.T
	v1     []Atom
	v2     string
	defers []func()
}

func (__ractx *_ra149ec09aCtx) _ra149ec09aStep1() {
	__ractx.v1 = parseAtoms(__ractx.v0, "( echo a; echo b )")
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aCond3() bool {
	return len(__ractx.v1) != 3
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep5() {
	__ractx.v0.Fatalf("atoms = %d, want 3", len(__ractx.v1))
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen4() {
	__ractx._ra149ec09aStep5()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIf2() {
	if __ractx._ra149ec09aCond3() {
		__ractx._ra149ec09aThen4()
	}
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aCond7() bool {
	return __ractx.v1[0].Op != OpStart || __ractx.v1[1].Op != OpSeq
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep9() {
	__ractx.v0.Fatalf("ops = %v %v", __ractx.v1[0].Op, __ractx.v1[1].Op)
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen8() {
	__ractx._ra149ec09aStep9()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIf6() {
	if __ractx._ra149ec09aCond7() {
		__ractx._ra149ec09aThen8()
	}
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aCond11() bool {
	return len(__ractx.v1[0].enters) != 1
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep13() {
	__ractx.v0.Fatalf("first atom enters = %d", len(__ractx.v1[0].enters))
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen12() {
	__ractx._ra149ec09aStep13()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIf10() {
	if __ractx._ra149ec09aCond11() {
		__ractx._ra149ec09aThen12()
	}
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aCond15() bool {
	return __ractx.v1[2].leave == nil
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aStep17() {
	__ractx.v0.Fatal("last atom is not the scope marker")
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aThen16() {
	__ractx._ra149ec09aStep17()
}
func (__ractx *_ra149ec09aCtx) _ra149ec09aIf14() {
	if __ractx._ra149ec09aCond15() {
		__ractx._ra149ec09aThen16()
	}
}
