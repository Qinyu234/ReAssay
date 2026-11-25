package world

import (
	"testing"
	"time"
)

func assertFinalAtomicWrite(t *testing.T, w *World, want string) {
	__ractx := &_ra35d646acCtx{v0: t, v1: w, v2: want}
	defer func() {
		value := recover()
		_ra35d646acRecoverReturn(value)
	}()
	defer func() {
		_ra35d646acRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra35d646acCtx struct {
	v0     *testing.T
	v1     *World
	v2     string
	v3     []byte
	v4     error
	v5     int
	v6     []string
	defers []func()
}

func (__ractx *_ra35d646acCtx) _ra35d646acStep1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra35d646acCtx) _ra35d646acInit3() {
	__ractx.v5 = 0
}
func (__ractx *_ra35d646acCtx) _ra35d646acCond4() bool {
	return __ractx.v5 < 20
}
func (__ractx *_ra35d646acCtx) _ra35d646acStep6() {
	__ractx.v3, __ractx.v4 = __ractx.v1.ReadBytes("big.txt")
}
func (__ractx *_ra35d646acCtx) _ra35d646acCond8() bool {
	return __ractx.v4 == nil
}
func (__ractx *_ra35d646acCtx) _ra35d646acThen9() {
	panic(_ra35d646acLoop{id: 1, breakLoop: true})
}
func (__ractx *_ra35d646acCtx) _ra35d646acIf7() {
	if __ractx._ra35d646acCond8() {
		__ractx._ra35d646acThen9()
	}
}
func (__ractx *_ra35d646acCtx) _ra35d646acStep10() {
	time.Sleep(2 * time.Millisecond)
}
func (__ractx *_ra35d646acCtx) _ra35d646acLoop5() {
	__ractx._ra35d646acStep6()
	__ractx._ra35d646acIf7()
	__ractx._ra35d646acStep10()
}
func (__ractx *_ra35d646acCtx) _ra35d646acPost11() {
	__ractx.v5++
}
func (__ractx *_ra35d646acCtx) _ra35d646acFor2() {
	__ractx._ra35d646acInit3()
	for __ractx._ra35d646acCond4() {
		if _ra35d646acRunLoop(1, func() {
			__ractx._ra35d646acLoop5()
		}) {
			return
		}
		__ractx._ra35d646acPost11()
	}
}
func (__ractx *_ra35d646acCtx) _ra35d646acCond13() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra35d646acCtx) _ra35d646acStep15() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra35d646acCtx) _ra35d646acThen14() {
	__ractx._ra35d646acStep15()
}
func (__ractx *_ra35d646acCtx) _ra35d646acIf12() {
	if __ractx._ra35d646acCond13() {
		__ractx._ra35d646acThen14()
	}
}
func (__ractx *_ra35d646acCtx) _ra35d646acCond17() bool {
	return string(__ractx.v3) != __ractx.v2
}
func (__ractx *_ra35d646acCtx) _ra35d646acStep19() {
	__ractx.v0.Fatalf("content length %d after the last write, want the full new content", len(__ractx.v3))
}
