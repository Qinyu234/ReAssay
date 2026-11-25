package filesystem

import (
	"reassay/world"
	"testing"
)

type _ra8bbd4c1fCtx struct {
	v0     *testing.T
	v1     *Manager
	v2     *world.Chain
	v3     []world.Record
	v4     error
	defers []func()
}

func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fStep1() {
	__ractx.v1, _, __ractx.v2 = newManager(__ractx.v0, map[string]string{"a.txt": "x\n"})
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fStep2() {
	runScript(__ractx.v0, __ractx.v1, "touch a.txt")
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fStep3() {
	__ractx.v3, __ractx.v4 = __ractx.v2.Records()
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fStep7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fThen6() {
	__ractx._ra8bbd4c1fStep7()
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fIf4() {
	if __ractx._ra8bbd4c1fCond5() {
		__ractx._ra8bbd4c1fThen6()
	}
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fCond9() bool {
	return len(__ractx.v3) != 0
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fStep11() {
	__ractx.v0.Fatalf("touch on an existing file recorded %d rows", len(__ractx.v3))
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fThen10() {
	__ractx._ra8bbd4c1fStep11()
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fIf8() {
	if __ractx._ra8bbd4c1fCond9() {
		__ractx._ra8bbd4c1fThen10()
	}
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fStep12() {
	runScript(__ractx.v0, __ractx.v1, "touch b.txt")
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fStep13() {
	__ractx.v3, _ = __ractx.v2.Records()
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fCond15() bool {
	return len(__ractx.v3) != 1
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fStep17() {
	__ractx.v0.Fatalf("touch on a missing file recorded %d rows", len(__ractx.v3))
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fThen16() {
	__ractx._ra8bbd4c1fStep17()
}
func (__ractx *_ra8bbd4c1fCtx) _ra8bbd4c1fIf14() {
	if __ractx._ra8bbd4c1fCond15() {
		__ractx._ra8bbd4c1fThen16()
	}
}
func (__ractx *_ra8bbd4c1fCtx) execute() {
	__ractx._ra8bbd4c1fStep1()
	__ractx._ra8bbd4c1fStep2()
	__ractx._ra8bbd4c1fStep3()
	__ractx._ra8bbd4c1fIf4()
	__ractx._ra8bbd4c1fIf8()
	__ractx._ra8bbd4c1fStep12()
	__ractx._ra8bbd4c1fStep13()
	__ractx._ra8bbd4c1fIf14()
}

var _ra8bbd4c1fReturn = &struct{}{}

type _ra8bbd4c1fLoop struct {
	id        int
	breakLoop bool
}
