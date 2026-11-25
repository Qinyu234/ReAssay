package hlc

import (
	"testing"
	"time"
)

func TestNowPhysicalClockBackward(t *testing.T) {
	__ractx := &_ra2e4a603dCtx{v0: t}
	defer func() {
		value := recover()
		_ra2e4a603dRecoverReturn(value)
	}()
	defer func() {
		_ra2e4a603dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra2e4a603dCtx struct {
	v0     *testing.T
	v1     *Clock
	v2     Stamp
	v3     Stamp
	v4     Stamp
	v5     Stamp
	defers []func()
	t7     []Stamp
}

func (__ractx *_ra2e4a603dCtx) _ra2e4a603dStep1() {
	__ractx.v1 = newClockAt(__ractx.v0, "node-b", 5000)
	__ractx.v2 = __ractx.v1.Now()
	__ractx.v1.now = func() time.Time {
		return time.UnixMilli(4000)
	}
	__ractx.v3 = __ractx.v1.Now()
	__ractx.v1.now = func() time.Time {
		return time.UnixMilli(1)
	}
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dStep2() {
	__ractx.v4 = __ractx.v1.Now()
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dStep3() {
	mustGreater(__ractx.v0, __ractx.v3, __ractx.v2, "after physical time moved back from 5000 to 4000")
	mustGreater(__ractx.v0, __ractx.v4, __ractx.v3, "after physical time moved back from 4000 to 1")
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dRangeValue5() {
	__ractx.t7 = []Stamp{__ractx.v3, __ractx.v4}
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dCond8() bool {
	return __ractx.v5.Wall != 5000
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dStep10() {
	__ractx.v0.Fatalf("Wall should keep the high-water mark 5000, actual %d (%v)", __ractx.v5.Wall, __ractx.v5)
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dThen9() {
	__ractx._ra2e4a603dStep10()
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dIf7() {
	if __ractx._ra2e4a603dCond8() {
		__ractx._ra2e4a603dThen9()
	}
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dLoop6() {
	__ractx._ra2e4a603dIf7()
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dRange4() {
	__ractx._ra2e4a603dRangeValue5()
	for _, __ractx.v5 = range __ractx.t7 {
		if _ra2e4a603dRunLoop(1, func() {
			__ractx._ra2e4a603dLoop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dCond12() bool {
	return __ractx.v3.Counter != 1 || __ractx.v4.Counter != 2
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dStep14() {
	__ractx.v0.Fatalf("Counter should keep increasing during the rollback, actual b=%d d=%d",
		__ractx.v3.Counter, __ractx.v4.Counter)
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dThen13() {
	__ractx._ra2e4a603dStep14()
}
func (__ractx *_ra2e4a603dCtx) _ra2e4a603dIf11() {
	if __ractx._ra2e4a603dCond12() {
		__ractx._ra2e4a603dThen13()
	}
}
func (__ractx *_ra2e4a603dCtx) execute() {
	__ractx._ra2e4a603dStep1()
	__ractx._ra2e4a603dStep2()
	__ractx._ra2e4a603dStep3()
	__ractx._ra2e4a603dRange4()
	__ractx._ra2e4a603dIf11()
}
