package world

import (
	"bytes"
	"os"
	"testing"
)

func TestChainReadsRecordLargerThanAnyLineLimit(t *testing.T) {
	__ractx := &_raa8d7f0bdCtx{v0: t}
	defer func() {
		value := recover()
		_raa8d7f0bdRecoverReturn(value)
	}()
	defer func() {
		_raa8d7f0bdRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa8d7f0bdCtx struct {
	v0     *testing.T
	v1     string
	v2     *Chain
	v3     error
	v4     []byte
	v5     Pair
	v6     error
	v7     os.FileInfo
	v8     []Record
	v9     int
	v10    error
	v11    error
	defers []func()
}

func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep1() {
	__ractx.v1 = __ractx.v0.TempDir()
	__ractx.v2, __ractx.v3 = OpenChain(__ractx.v1)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdCond3() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep5() {
	__ractx.v0.Fatalf("open chain: %v", __ractx.v3)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdThen4() {
	__ractx._raa8d7f0bdStep5()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIf2() {
	if __ractx._raa8d7f0bdCond3() {
		__ractx._raa8d7f0bdThen4()
	}
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep6() {
	__ractx.v4 = bytes.Repeat([]byte("x"), 17<<20)
	__ractx.v5 = Pair{Forward: Op{Kind: KindRedirect,
		Path: "node_modules/pkg/index.js", Content: __ractx.v4},
		Inverse: Op{Kind: KindUnlink, Path: "node_modules/pkg/index.js"}}
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdCond8() bool {
	return __ractx.v6 != nil
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIfInit9() {
	_, __ractx.v6 = __ractx.v2.Append("npm install", []Pair{__ractx.v5})
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep11() {
	__ractx.v0.Fatalf("write one big record: %v", __ractx.v6)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdThen10() {
	__ractx._raa8d7f0bdStep11()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIf7() {
	__ractx._raa8d7f0bdIfInit9()
	if __ractx._raa8d7f0bdCond8() {
		__ractx._raa8d7f0bdThen10()
	}
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep12() {
	__ractx.v7, __ractx.v3 = os.Stat(__ractx.v2.Path())
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdCond14() bool {
	return __ractx.v3 != nil
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdStep16() {
	__ractx.v0.Fatalf("stat chain file: %v", __ractx.v3)
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdThen15() {
	__ractx._raa8d7f0bdStep16()
}
func (__ractx *_raa8d7f0bdCtx) _raa8d7f0bdIf13() {
	if __ractx._raa8d7f0bdCond14() {
		__ractx._raa8d7f0bdThen15()
	}
}
