package hlc

import "testing"

func TestParseStampRoundTrip(t *testing.T) {
	__ractx := &_race898e4Ctx{v0: t}
	defer func() {
		value := recover()
		_race898e4RecoverReturn(value)
	}()
	defer func() {
		_race898e4RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _race898e4Ctx struct {
	v0     *testing.T
	v1     []Stamp
	v2     Stamp
	v3     string
	v4     Stamp
	v5     error
	v6     []string
	v7     string
	v8     Stamp
	v9     error
	defers []func()
	t11    []Stamp
	t12    []string
}

func (__ractx *_race898e4Ctx) _race898e4Step1() {
	__ractx.v1 = []Stamp{{}, {Wall: 1_700_000_000_000, Counter: 0,
		Node: "n1"}, {Wall: 1_700_000_000_000, Counter: 42,
		Node: "node-with-dash"}, {Wall: 1, Counter: maxCounter,
		Node: "node-unicode"}, {Wall: 9999999999999, Counter: 0, Node: ""}}
}
func (__ractx *_race898e4Ctx) _race898e4RangeValue3() {
	__ractx.t11 = __ractx.v1
}
func (__ractx *_race898e4Ctx) _race898e4Step5() {
	__ractx.v3 = __ractx.v2.String()
	__ractx.v4, __ractx.v5 = ParseStamp(__ractx.v3)
}
func (__ractx *_race898e4Ctx) _race898e4Cond7() bool {
	return __ractx.v5 != nil
}
func (__ractx *_race898e4Ctx) _race898e4Step9() {
	__ractx.v0.Fatalf("ParseStamp(%q) failed: %v", __ractx.v3, __ractx.v5)
}
func (__ractx *_race898e4Ctx) _race898e4Then8() {
	__ractx._race898e4Step9()
}
func (__ractx *_race898e4Ctx) _race898e4If6() {
	if __ractx._race898e4Cond7() {
		__ractx._race898e4Then8()
	}
}
func (__ractx *_race898e4Ctx) _race898e4Cond11() bool {
	return __ractx.v4 != __ractx.v2
}
func (__ractx *_race898e4Ctx) _race898e4Step13() {
	__ractx.v0.Fatalf("round trip mismatch: %+v -> %q -> %+v", __ractx.v2, __ractx.v3, __ractx.v4)
}
func (__ractx *_race898e4Ctx) _race898e4Then12() {
	__ractx._race898e4Step13()
}
func (__ractx *_race898e4Ctx) _race898e4If10() {
	if __ractx._race898e4Cond11() {
		__ractx._race898e4Then12()
	}
}
func (__ractx *_race898e4Ctx) _race898e4Loop4() {
	__ractx._race898e4Step5()
	__ractx._race898e4If6()
	__ractx._race898e4If10()
}
func (__ractx *_race898e4Ctx) _race898e4Range2() {
	__ractx._race898e4RangeValue3()
	for _, __ractx.v2 = range __ractx.t11 {
		if _race898e4RunLoop(1, func() {
			__ractx._race898e4Loop4()
		}) {
			return
		}
	}
}
