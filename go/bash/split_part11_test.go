package bash

import (
	"reflect"
	"testing"
)

func TestDollarIsSpecialOnlyBeforeAnExpansion(t *testing.T) {
	__ractx := &_ra82f30f9aCtx{v0: t}
	defer func() {
		value := recover()
		_ra82f30f9aRecoverReturn(value)
	}()
	defer func() {
		_ra82f30f9aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra82f30f9aCtx struct {
	v0     *testing.T
	v1     string
	v2     error
	v3     []string
	v4     []string
	v5     []string
	v6     []string
	v7     []string
	v8     []string
	defers []func()
	t10    []string
}

func (__ractx *_ra82f30f9aCtx) _ra82f30f9aRangeValue2() {
	__ractx.t10 = []string{"echo $HOME", "echo ${x}", "echo $((1+2))", "echo $?", "echo $1", "echo $_x"}
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aCond5() bool {
	return __ractx.v2 == nil
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aIfInit6() {
	_, __ractx.v2 = Split(__ractx.v1)
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aStep8() {
	__ractx.v0.Errorf("accepted expansion: %q", __ractx.v1)
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aThen7() {
	__ractx._ra82f30f9aStep8()
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aIf4() {
	__ractx._ra82f30f9aIfInit6()
	if __ractx._ra82f30f9aCond5() {
		__ractx._ra82f30f9aThen7()
	}
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aLoop3() {
	__ractx._ra82f30f9aIf4()
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aRange1() {
	__ractx._ra82f30f9aRangeValue2()
	for _, __ractx.v1 = range __ractx.t10 {
		if _ra82f30f9aRunLoop(1, func() {
			__ractx._ra82f30f9aLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aCond10() bool {
	return !reflect.DeepEqual(__ractx.v3, __ractx.v4)
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aIfInit11() {
	__ractx.v3, __ractx.v4 = wordList(__ractx.v0, `echo s/$/x/`), []string{"echo", "s/$/x/"}
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aStep13() {
	__ractx.v0.Fatalf("got %q want %q", __ractx.v3, __ractx.v4)
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aThen12() {
	__ractx._ra82f30f9aStep13()
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aIf9() {
	__ractx._ra82f30f9aIfInit11()
	if __ractx._ra82f30f9aCond10() {
		__ractx._ra82f30f9aThen12()
	}
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aCond15() bool {
	return !reflect.DeepEqual(__ractx.v5, __ractx.v6)
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aIfInit16() {
	__ractx.v5, __ractx.v6 = wordList(__ractx.v0, "echo a$ b"), []string{"echo", "a$", "b"}
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aStep18() {
	__ractx.v0.Fatalf("got %q want %q", __ractx.v5, __ractx.v6)
}
func (__ractx *_ra82f30f9aCtx) _ra82f30f9aThen17() {
	__ractx._ra82f30f9aStep18()
}
