package bash

import "testing"

func TestBraceGroupParsesWithTrailingSemi(t *testing.T) {
	__ractx := &_ra9acea2cdCtx{v0: t}
	defer func() {
		value := recover()
		_ra9acea2cdRecoverReturn(value)
	}()
	defer func() {
		_ra9acea2cdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra9acea2cdCtx struct {
	v0     *testing.T
	v1     []Atom
	defers []func()
}

func (__ractx *_ra9acea2cdCtx) _ra9acea2cdStep1() {
	__ractx.v1 = parseAtoms(__ractx.v0, "{ cd sub; cat x; }")
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdCond3() bool {
	return len(__ractx.v1) != 3 || __ractx.v1[2].leave == nil
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdStep5() {
	__ractx.v0.Fatalf("atoms = %d", len(__ractx.v1))
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdThen4() {
	__ractx._ra9acea2cdStep5()
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdIf2() {
	if __ractx._ra9acea2cdCond3() {
		__ractx._ra9acea2cdThen4()
	}
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdCond7() bool {
	return __ractx.v1[0].enters[0].subshell
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdStep9() {
	__ractx.v0.Fatal("{ } must not be a subshell")
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdThen8() {
	__ractx._ra9acea2cdStep9()
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdIf6() {
	if __ractx._ra9acea2cdCond7() {
		__ractx._ra9acea2cdThen8()
	}
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdCond11() bool {
	return __ractx.v1[2].Text != "}"
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdStep13() {
	__ractx.v0.Fatalf("marker text = %q", __ractx.v1[2].Text)
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdThen12() {
	__ractx._ra9acea2cdStep13()
}
func (__ractx *_ra9acea2cdCtx) _ra9acea2cdIf10() {
	if __ractx._ra9acea2cdCond11() {
		__ractx._ra9acea2cdThen12()
	}
}
func (__ractx *_ra9acea2cdCtx) execute() {
	__ractx._ra9acea2cdStep1()
	__ractx._ra9acea2cdIf2()
	__ractx._ra9acea2cdIf6()
	__ractx._ra9acea2cdIf10()
}

var _ra9acea2cdReturn = &struct{}{}

type _ra9acea2cdLoop struct {
	id        int
	breakLoop bool
}

func _ra9acea2cdRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9acea2cdRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9acea2cdReturn {
		panic(value)
	}
}
