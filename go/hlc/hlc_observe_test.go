package hlc

import "testing"

func TestObserveFuture(t *testing.T) {
	const wall = int64(1_700_000_000_000)
	c := newClockAt(t, "node-local", wall)
	before := c.Now()
	remote := Stamp{Wall: wall + 60_000, Counter: 7, Node: "node-remote"}
	got, err := c.Observe(remote)
	if err != nil {
		t.Fatalf("Observe should not fail for a future stamp within the bound: %v", err)
	}
	if got.Wall != remote.Wall {
		t.Fatalf("Wall after observing a future stamp = %d, want it to jump to %d", got.Wall, remote.Wall)
	}
	if got.Counter != remote.Counter+1 {
		t.Fatalf("Counter = %d, want remote.Counter+1 = %d", got.Counter, remote.Counter+1)
	}
	if got.Node != "node-local" {
		t.Fatalf("the stamp produced by Observe should belong to the local node, actual Node=%q", got.Node)
	}
	mustGreater(t, got, remote, "return value of Observe for a future stamp")
	mustGreater(t, got, before, "Observe for a future stamp relative to the previous local stamp")
	if c.Last() != got {
		t.Fatalf("Last() = %v, want the Observe return value %v", c.Last(), got)
	}
}
func TestObservePast(t *testing.T) {
	__ractx := &_ra3ebbd384Ctx{v0: t}
	defer func() {
		value := recover()
		_ra3ebbd384RecoverReturn(value)
	}()
	defer func() {
		_ra3ebbd384RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3ebbd384Ctx struct {
	v0     *testing.T
	v1     *Clock
	v2     Stamp
	v3     Stamp
	v4     Stamp
	v5     error
	defers []func()
}

func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Step1() {
	__ractx.v1 = newClockAt(__ractx.v0, "node-local", 5000)
	__ractx.v2 = __ractx.v1.Now()
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Step2() {
	__ractx.v3 = Stamp{Wall: 1000, Counter: 99, Node: "node-remote"}
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Step3() {
	__ractx.v4, __ractx.v5 = __ractx.v1.Observe(__ractx.v3)
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Cond5() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Step7() {
	__ractx.v0.Fatalf("Observe should not fail for a past stamp: %v", __ractx.v5)
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Then6() {
	__ractx._ra3ebbd384Step7()
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384If4() {
	if __ractx._ra3ebbd384Cond5() {
		__ractx._ra3ebbd384Then6()
	}
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Cond9() bool {
	return __ractx.v4.Wall != 5000
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Step11() {
	__ractx.v0.Fatalf("Wall after observing a past stamp = %d, must not go back from 5000", __ractx.v4.Wall)
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Then10() {
	__ractx._ra3ebbd384Step11()
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384If8() {
	if __ractx._ra3ebbd384Cond9() {
		__ractx._ra3ebbd384Then10()
	}
}
func (__ractx *_ra3ebbd384Ctx) _ra3ebbd384Cond13() bool {
	return __ractx.v4.Counter != __ractx.v2.Counter+1
}
