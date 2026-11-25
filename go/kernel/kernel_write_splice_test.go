package kernel

import (
	"reassay/world"
	"testing"
)

func TestWriteFileUsesMinimalSplice(t *testing.T) {
	__ractx := &_ra8480cfadCtx{v0: t}
	defer func() {
		value := recover()
		_ra8480cfadRecoverReturn(value)
	}()
	defer func() {
		_ra8480cfadRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra8480cfadCtx struct {
	v0     *testing.T
	v1     *K
	v2     []byte
	v3     error
	v4     []byte
	v5     error
	v6     []world.Record
	v7     error
	v8     world.Record
	v9     world.Kind
	v10    string
	defers []func()
}

func (__ractx *_ra8480cfadCtx) _ra8480cfadStep1() {
	__ractx.v1 = openK(__ractx.v0)
	__ractx.v2 = []byte("hello world\n")
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadIfInit4() {
	_, __ractx.v3 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", __ractx.v2, "")
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadStep6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadThen5() {
	__ractx._ra8480cfadStep6()
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadIf2() {
	__ractx._ra8480cfadIfInit4()
	if __ractx._ra8480cfadCond3() {
		__ractx._ra8480cfadThen5()
	}
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadStep7() {
	__ractx.v4 = []byte("hello brave world\n")
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadCond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadIfInit10() {
	_, __ractx.v5 = __ractx.v1.WriteFile(Meta{Actor: ActorHuman}, "a.txt", __ractx.v4, Digest(__ractx.v2))
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadStep12() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadThen11() {
	__ractx._ra8480cfadStep12()
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadIf8() {
	__ractx._ra8480cfadIfInit10()
	if __ractx._ra8480cfadCond9() {
		__ractx._ra8480cfadThen11()
	}
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadStep13() {
	__ractx.v6, __ractx.v7 = __ractx.v1.Chain().Records()
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadCond15() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadStep17() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadThen16() {
	__ractx._ra8480cfadStep17()
}
func (__ractx *_ra8480cfadCtx) _ra8480cfadIf14() {
	if __ractx._ra8480cfadCond15() {
		__ractx._ra8480cfadThen16()
	}
}
