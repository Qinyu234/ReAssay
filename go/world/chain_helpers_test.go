package world

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func rewriteChain(t *testing.T, chain *Chain, records []Record) {
	__ractx := &_rad61b432fCtx{v0: t, v1: chain, v2: records}
	defer func() {
		value := recover()
		_rad61b432fRecoverReturn(value)
	}()
	defer func() {
		_rad61b432fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rad61b432fCtx struct {
	v0     *testing.T
	v1     *Chain
	v2     []Record
	v3     strings.Builder
	v4     Record
	v5     []byte
	v6     error
	v7     error
	defers []func()
	t9     []Record
}

func (__ractx *_rad61b432fCtx) _rad61b432fStep1() {
	__ractx.v0.Helper()
}
func (__ractx *_rad61b432fCtx) _rad61b432fRangeValue3() {
	__ractx.t9 = __ractx.v2
}
func (__ractx *_rad61b432fCtx) _rad61b432fStep5() {
	__ractx.v5, __ractx.v6 = json.Marshal(__ractx.v4)
}
func (__ractx *_rad61b432fCtx) _rad61b432fCond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rad61b432fCtx) _rad61b432fStep9() {
	__ractx.v0.Fatalf("marshal: %v", __ractx.v6)
}
func (__ractx *_rad61b432fCtx) _rad61b432fThen8() {
	__ractx._rad61b432fStep9()
}
func (__ractx *_rad61b432fCtx) _rad61b432fIf6() {
	if __ractx._rad61b432fCond7() {
		__ractx._rad61b432fThen8()
	}
}
func (__ractx *_rad61b432fCtx) _rad61b432fStep10() {
	__ractx.v3.Write(__ractx.v5)
	__ractx.v3.WriteByte('\n')
}
func (__ractx *_rad61b432fCtx) _rad61b432fLoop4() {
	__ractx._rad61b432fStep5()
	__ractx._rad61b432fIf6()
	__ractx._rad61b432fStep10()
}
func (__ractx *_rad61b432fCtx) _rad61b432fRange2() {
	__ractx._rad61b432fRangeValue3()
	for _, __ractx.v4 = range __ractx.t9 {
		if _rad61b432fRunLoop(1, func() {
			__ractx._rad61b432fLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_rad61b432fCtx) _rad61b432fCond12() bool {
	return __ractx.v7 != nil
}
func (__ractx *_rad61b432fCtx) _rad61b432fIfInit13() {
	__ractx.v7 = os.WriteFile(__ractx.v1.Path(), []byte(__ractx.v3.String()), 0o644)
}
func (__ractx *_rad61b432fCtx) _rad61b432fStep15() {
	__ractx.v0.Fatalf("rewrite chain: %v", __ractx.v7)
}
func (__ractx *_rad61b432fCtx) _rad61b432fThen14() {
	__ractx._rad61b432fStep15()
}
func (__ractx *_rad61b432fCtx) _rad61b432fIf11() {
	__ractx._rad61b432fIfInit13()
	if __ractx._rad61b432fCond12() {
		__ractx._rad61b432fThen14()
	}
}
