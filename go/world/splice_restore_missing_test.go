package world

import (
	"strings"
	"testing"
)

func TestSpliceRestoreRejectsMissingAndEmptyPost(t *testing.T) {
	__ractx := &_raeaf5b98aCtx{v0: t}
	defer func() {
		value := recover()
		_raeaf5b98aRecoverReturn(value)
	}()
	defer func() {
		_raeaf5b98aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raeaf5b98aCtx struct {
	v0     *testing.T
	v1     *World
	v2     error
	v3     error
	v4     error
	v5     []byte
	v6     error
	defers []func()
}

func (__ractx *_raeaf5b98aCtx) _raeaf5b98aStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aIfInit4() {
	__ractx.v2 = __ractx.v1.WriteBytes("p", []byte("abc"))
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aStep6() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aThen5() {
	__ractx._raeaf5b98aStep6()
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aIf2() {
	__ractx._raeaf5b98aIfInit4()
	if __ractx._raeaf5b98aCond3() {
		__ractx._raeaf5b98aThen5()
	}
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aCond8() bool {
	return __ractx.v3 == nil || !strings.Contains(__ractx.v3.Error(), "no longer in the file")
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aIfInit9() {
	__ractx.v3 = (Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("X"), Post: []byte("zz"), Off: 0}).Apply(__ractx.v1)
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aStep11() {
	__ractx.v0.Fatalf("missing post error = %v", __ractx.v3)
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aThen10() {
	__ractx._raeaf5b98aStep11()
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aIf7() {
	__ractx._raeaf5b98aIfInit9()
	if __ractx._raeaf5b98aCond8() {
		__ractx._raeaf5b98aThen10()
	}
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aCond13() bool {
	return __ractx.v4 == nil || !strings.Contains(__ractx.v4.Error(), "no locatable bytes")
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aIfInit14() {
	__ractx.v4 = (Op{Kind: KindSpliceRestore, Path: "p", Pre: []byte("X"), Off: 1}).Apply(__ractx.v1)
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aStep16() {
	__ractx.v0.Fatalf("empty post error = %v", __ractx.v4)
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aThen15() {
	__ractx._raeaf5b98aStep16()
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aIf12() {
	__ractx._raeaf5b98aIfInit14()
	if __ractx._raeaf5b98aCond13() {
		__ractx._raeaf5b98aThen15()
	}
}
func (__ractx *_raeaf5b98aCtx) _raeaf5b98aStep17() {
	__ractx.v5, __ractx.v6 = __ractx.v1.ReadBytes("p")
}
