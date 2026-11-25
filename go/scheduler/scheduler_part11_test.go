package scheduler

import (
	"context"
	"sync/atomic"
)

func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6For2() {
	__ractx._raa0abdcd6Init3()
	for __ractx._raa0abdcd6Cond4() {
		if _raa0abdcd6RunLoop(1, func() {
			__ractx._raa0abdcd6Loop5()
		}) {
			return
		}
		__ractx._raa0abdcd6Post7()
	}
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Step8() {
	__ractx.v4 = New(Limits{MaxParallel: 4, MaxTasks: 2}).Run(context.Background(), __ractx.v2)
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Cond10() bool {
	return len(__ractx.v4) != 4
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Step12() {
	__ractx.v0.Fatalf("outcome count = %d, want 4", len(__ractx.v4))
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Then11() {
	__ractx._raa0abdcd6Step12()
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6If9() {
	if __ractx._raa0abdcd6Cond10() {
		__ractx._raa0abdcd6Then11()
	}
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Cond14() bool {
	return atomic.LoadInt32(&__ractx.v1) != 2
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Step16() {
	__ractx.v0.Fatalf("ran %d tasks, want 2; tasks beyond MaxTasks must be rejected"+", not silently dropped", __ractx.v1)
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Then15() {
	__ractx._raa0abdcd6Step16()
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6If13() {
	if __ractx._raa0abdcd6Cond14() {
		__ractx._raa0abdcd6Then15()
	}
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Init18() {
	__ractx.v5 = 0
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Cond19() bool {
	return __ractx.v5 < 2
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Cond22() bool {
	return __ractx.v4[__ractx.v5].Err != nil
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Step24() {
	__ractx.v0.Fatalf("outcome %d failed: %v", __ractx.v5, __ractx.v4[__ractx.v5].Err)
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Then23() {
	__ractx._raa0abdcd6Step24()
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6If21() {
	if __ractx._raa0abdcd6Cond22() {
		__ractx._raa0abdcd6Then23()
	}
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Loop20() {
	__ractx._raa0abdcd6If21()
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Post25() {
	__ractx.v5++
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6For17() {
	__ractx._raa0abdcd6Init18()
	for __ractx._raa0abdcd6Cond19() {
		if _raa0abdcd6RunLoop(2, func() {
			__ractx._raa0abdcd6Loop20()
		}) {
			return
		}
		__ractx._raa0abdcd6Post25()
	}
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Init27() {
	__ractx.v6 = 2
}
func (__ractx *_raa0abdcd6Ctx) _raa0abdcd6Cond28() bool {
	return __ractx.v6 < 4
}
