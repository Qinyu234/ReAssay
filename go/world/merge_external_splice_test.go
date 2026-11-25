package world

import (
	"strings"
	"testing"
)

func TestMergeExternalSpliceIsMinimal(t *testing.T) {
	__ractx := &_raf09c6dcaCtx{v0: t}
	defer func() {
		value := recover()
		_raf09c6dcaRecoverReturn(value)
	}()
	defer func() {
		_raf09c6dcaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf09c6dcaCtx struct {
	v0     *testing.T
	v1     *World
	v2     []byte
	v3     error
	v4     *Snapshot
	v5     error
	v6     []byte
	v7     error
	v8     *Snapshot
	v9     []Pair
	v10    Op
	v11    error
	v12    []byte
	defers []func()
}

func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep1() {
	__ractx.v1 = tempWorld(__ractx.v0)
	__ractx.v2 = []byte(strings.Repeat("0123456789", 200) + "\n")
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIfInit4() {
	__ractx.v3 = __ractx.v1.WriteBytes("big.txt", __ractx.v2)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep6() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen5() {
	__ractx._raf09c6dcaStep6()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf2() {
	__ractx._raf09c6dcaIfInit4()
	if __ractx._raf09c6dcaCond3() {
		__ractx._raf09c6dcaThen5()
	}
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep7() {
	__ractx.v4, __ractx.v5 = __ractx.v1.Capture()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep11() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen10() {
	__ractx._raf09c6dcaStep11()
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIf8() {
	if __ractx._raf09c6dcaCond9() {
		__ractx._raf09c6dcaThen10()
	}
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep12() {
	__ractx.v6 = append([]byte(nil), __ractx.v2...)
	__ractx.v6[1000] = 'X'
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaCond14() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaIfInit15() {
	__ractx.v7 = __ractx.v1.WriteBytes("big.txt", __ractx.v6)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaStep17() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_raf09c6dcaCtx) _raf09c6dcaThen16() {
	__ractx._raf09c6dcaStep17()
}
