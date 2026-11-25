package telemetry

import (
	"os"
	"strings"
	"testing"
)

func readLines(t *testing.T, path string) (result1 [][]byte) {
	__ractx := &_ra48a0901fCtx{v0: t, v1: path}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra48a0901fRecoverReturn(value)
	}()
	defer func() {
		_ra48a0901fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra48a0901fCtx struct {
	v0     *testing.T
	v1     string
	t2     [][]byte
	v3     []byte
	v4     error
	v5     string
	v6     []string
	v7     [][]byte
	v8     string
	defers []func()
	t10    []string
}

func (__ractx *_ra48a0901fCtx) _ra48a0901fStep1() {
	__ractx.v0.Helper()
	__ractx.v3, __ractx.v4 = os.ReadFile(__ractx.v1)
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fCond3() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fStep5() {
	__ractx.v0.Fatalf("read trace file %s: %v", __ractx.v1, __ractx.v4)
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fThen4() {
	__ractx._ra48a0901fStep5()
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fIf2() {
	if __ractx._ra48a0901fCond3() {
		__ractx._ra48a0901fThen4()
	}
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fStep6() {
	__ractx.v5 = strings.TrimSpace(string(__ractx.v3))
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fCond8() bool {
	return __ractx.v5 == ""
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fThen9() {
	{
		__ractx.t2 = nil
		panic(_ra48a0901fReturn)
	}
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fIf7() {
	if __ractx._ra48a0901fCond8() {
		__ractx._ra48a0901fThen9()
	}
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fStep10() {
	__ractx.v6 = strings.Split(__ractx.v5, "\n")
	__ractx.v7 = make([][]byte, 0, len(__ractx.v6))
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fRangeValue12() {
	__ractx.t10 = __ractx.v6
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fStep14() {
	__ractx.v7 = append(__ractx.v7, []byte(__ractx.v8))
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fLoop13() {
	__ractx._ra48a0901fStep14()
}
func (__ractx *_ra48a0901fCtx) _ra48a0901fRange11() {
	__ractx._ra48a0901fRangeValue12()
	for _, __ractx.v8 = range __ractx.t10 {
		if _ra48a0901fRunLoop(1, func() {
			__ractx._ra48a0901fLoop13()
		}) {
			return
		}
	}
}
