package hlc

import "testing"

func _race898e4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _race898e4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestCounterOverflowRollsIntoWall(t *testing.T) {
	__ractx := &_ra6ff36c4fCtx{v0: t}
	defer func() {
		value := recover()
		_ra6ff36c4fRecoverReturn(value)
	}()
	defer func() {
		_ra6ff36c4fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra6ff36c4fCtx struct {
	v0     *testing.T
	v1     *Clock
	v2     Stamp
	defers []func()
}

func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fStep1() {
	__ractx.v1 = newClockAt(__ractx.v0, "node-overflow", 1000)
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fStep2() {
	__ractx.v1.mu.Lock()
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fStep3() {
	__ractx.v1.wall = 1000
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fStep4() {
	__ractx.v1.counter = maxCounter
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fStep5() {
	__ractx.v1.started = true
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fStep6() {
	__ractx.v1.mu.Unlock()
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fStep7() {
	__ractx.v2 = __ractx.v1.Now()
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fCond9() bool {
	return __ractx.v2.Wall != 1001 || __ractx.v2.Counter != 0
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fStep11() {
	__ractx.v0.Fatalf("after counter overflow = %v, want Wall=1001 Counter=0", __ractx.v2)
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fThen10() {
	__ractx._ra6ff36c4fStep11()
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fIf8() {
	if __ractx._ra6ff36c4fCond9() {
		__ractx._ra6ff36c4fThen10()
	}
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fCond13() bool {
	return len(__ractx.v2.String()) != wallDigits+1+counterDigits+1+len(__ractx.v2.Node)
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fStep15() {
	__ractx.v0.Fatalf("encoding width broken after overflow: %q", __ractx.v2.String())
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fThen14() {
	__ractx._ra6ff36c4fStep15()
}
func (__ractx *_ra6ff36c4fCtx) _ra6ff36c4fIf12() {
	if __ractx._ra6ff36c4fCond13() {
		__ractx._ra6ff36c4fThen14()
	}
}
