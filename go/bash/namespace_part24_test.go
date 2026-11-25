package bash

import (
	"reassay/world"
	"testing"
)

func TestGrepAndFindResolveFromCurrentDirectory(t *testing.T) {
	__ractx := &_ra378bd6bbCtx{v0: t}
	defer func() {
		value := recover()
		_ra378bd6bbRecoverReturn(value)
	}()
	defer func() {
		_ra378bd6bbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra378bd6bbCtx struct {
	v0     *testing.T
	v1     *world.World
	v2     Mount
	v3     string
	v4     error
	defers []func()
}

func (__ractx *_ra378bd6bbCtx) _ra378bd6bbStep1() {
	__ractx.v1 = newNamespaceWorld(__ractx.v0,
		map[string]string{"d/a.txt": "one\n", "d/b.go": "two\n", "top.txt": "one\n"})
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbStep2() {
	__ractx.v2 = testMount()
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbStep3() {
	__ractx.v3, _, _, __ractx.v4 = runNamespace(__ractx.v0,
		__ractx.v1, __ractx.v2, __ractx.v2.Path(), "cd d ; grep -n one *.txt")
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbStep7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbThen6() {
	__ractx._ra378bd6bbStep7()
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbIf4() {
	if __ractx._ra378bd6bbCond5() {
		__ractx._ra378bd6bbThen6()
	}
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbCond9() bool {
	return __ractx.v3 != "d/a.txt:1:one\n"
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbStep11() {
	__ractx.v0.Fatalf("grep output = %q", __ractx.v3)
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbThen10() {
	__ractx._ra378bd6bbStep11()
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbIf8() {
	if __ractx._ra378bd6bbCond9() {
		__ractx._ra378bd6bbThen10()
	}
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbStep12() {
	__ractx.v3, _, _, __ractx.v4 = runNamespace(__ractx.v0,
		__ractx.v1, __ractx.v2, __ractx.v2.Path(), "cd d ; find . -name *.txt")
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbCond14() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbStep16() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbThen15() {
	__ractx._ra378bd6bbStep16()
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbIf13() {
	if __ractx._ra378bd6bbCond14() {
		__ractx._ra378bd6bbThen15()
	}
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbCond18() bool {
	return __ractx.v3 != "d/a.txt\n"
}
func (__ractx *_ra378bd6bbCtx) _ra378bd6bbStep20() {
	__ractx.v0.Fatalf("find output = %q", __ractx.v3)
}
