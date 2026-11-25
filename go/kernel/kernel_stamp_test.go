package kernel

import (
	"reassay/hlc"
	"reassay/world"
	"testing"
)

func TestStampsIncrease(t *testing.T) {
	__ractx := &_radb5f250cCtx{v0: t}
	defer func() {
		value := recover()
		_radb5f250cRecoverReturn(value)
	}()
	defer func() {
		_radb5f250cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _radb5f250cCtx struct {
	v0     *testing.T
	v1     *K
	v2     Receipt
	v3     error
	v4     Receipt
	v5     hlc.Stamp
	v6     hlc.Stamp
	defers []func()
}

func (__ractx *_radb5f250cCtx) _radb5f250cStep1() {
	__ractx.v1 = openK(__ractx.v0)
	__ractx.v2, __ractx.v3 = __ractx.v1.Apply(Meta{Actor: ActorModel},
		[]world.Op{{Kind: world.KindRedirect, Path: "a.txt", Content: []byte("1")}})
}
func (__ractx *_radb5f250cCtx) _radb5f250cCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_radb5f250cCtx) _radb5f250cStep5() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_radb5f250cCtx) _radb5f250cThen4() {
	__ractx._radb5f250cStep5()
}
func (__ractx *_radb5f250cCtx) _radb5f250cIf2() {
	if __ractx._radb5f250cCond3() {
		__ractx._radb5f250cThen4()
	}
}
func (__ractx *_radb5f250cCtx) _radb5f250cStep6() {
	__ractx.v4, __ractx.v3 = __ractx.v1.Apply(Meta{Actor: ActorModel},
		[]world.Op{{Kind: world.KindRedirect, Path: "b.txt", Content: []byte("2")}})
}
func (__ractx *_radb5f250cCtx) _radb5f250cCond8() bool {
	return __ractx.v3 != nil
}
func (__ractx *_radb5f250cCtx) _radb5f250cStep10() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_radb5f250cCtx) _radb5f250cThen9() {
	__ractx._radb5f250cStep10()
}
func (__ractx *_radb5f250cCtx) _radb5f250cIf7() {
	if __ractx._radb5f250cCond8() {
		__ractx._radb5f250cThen9()
	}
}
func (__ractx *_radb5f250cCtx) _radb5f250cStep11() {
	__ractx.v5, __ractx.v3 = hlc.ParseStamp(__ractx.v2.Stamp)
}
func (__ractx *_radb5f250cCtx) _radb5f250cCond13() bool {
	return __ractx.v3 != nil
}
func (__ractx *_radb5f250cCtx) _radb5f250cStep15() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_radb5f250cCtx) _radb5f250cThen14() {
	__ractx._radb5f250cStep15()
}
func (__ractx *_radb5f250cCtx) _radb5f250cIf12() {
	if __ractx._radb5f250cCond13() {
		__ractx._radb5f250cThen14()
	}
}
func (__ractx *_radb5f250cCtx) _radb5f250cStep16() {
	__ractx.v6, __ractx.v3 = hlc.ParseStamp(__ractx.v4.Stamp)
}
func (__ractx *_radb5f250cCtx) _radb5f250cCond18() bool {
	return __ractx.v3 != nil
}
func (__ractx *_radb5f250cCtx) _radb5f250cStep20() {
	__ractx.v0.Fatal(__ractx.v3)
}
