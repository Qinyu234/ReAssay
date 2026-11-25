package hlc

import "sort"

func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Range18() {
	__ractx._racd4ee3e4RangeValue19()
	for __ractx.v8 = range __ractx.t21 {
		if _racd4ee3e4RunLoop(3, func() {
			__ractx._racd4ee3e4Loop20()
		}) {
			return
		}
	}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step32() {
	__ractx.v14 = Stamp{Wall: 1, Counter: 1, Node: "alpha"}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step33() {
	__ractx.v15 = Stamp{Wall: 1, Counter: 1, Node: "beta"}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Cond35() bool {
	return Compare(__ractx.v14, __ractx.v15) >= 0 || Compare(__ractx.v15, __ractx.v14) <= 0
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step37() {
	__ractx.v0.Fatalf("same (Wall,Counter) should sort by Node: Compare(alpha,beta)=%d", Compare(__ractx.v14, __ractx.v15))
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Then36() {
	__ractx._racd4ee3e4Step37()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4If34() {
	if __ractx._racd4ee3e4Cond35() {
		__ractx._racd4ee3e4Then36()
	}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Cond39() bool {
	return __ractx.v14.String() >= __ractx.v15.String()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step41() {
	__ractx.v0.Fatalf("Node string order should agree as well: %q >= %q", __ractx.v14.String(), __ractx.v15.String())
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Then40() {
	__ractx._racd4ee3e4Step41()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4If38() {
	if __ractx._racd4ee3e4Cond39() {
		__ractx._racd4ee3e4Then40()
	}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step42() {
	__ractx.v16 = append([]Stamp(nil), __ractx.v1...)
	sort.Slice(__ractx.v16, func(i, j int) bool {
		return Compare(__ractx.v16[i], __ractx.v16[j]) < 0
	})
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Init44() {
	__ractx.v17 = 1
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Cond45() bool {
	return __ractx.v17 < len(__ractx.v16)
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Cond48() bool {
	return Compare(__ractx.v16[__ractx.v17-1], __ractx.v16[__ractx.v17]) >= 0
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Step50() {
	__ractx.v0.Fatalf("after sorting, item %d/%d is not strictly increasing: %v >= %v",
		__ractx.v17-1, __ractx.v17, __ractx.v16[__ractx.v17-1], __ractx.v16[__ractx.v17])
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Then49() {
	__ractx._racd4ee3e4Step50()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4If47() {
	if __ractx._racd4ee3e4Cond48() {
		__ractx._racd4ee3e4Then49()
	}
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Loop46() {
	__ractx._racd4ee3e4If47()
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4Post51() {
	__ractx.v17++
}
func (__ractx *_racd4ee3e4Ctx) _racd4ee3e4For43() {
	__ractx._racd4ee3e4Init44()
	for __ractx._racd4ee3e4Cond45() {
		if _racd4ee3e4RunLoop(6, func() {
			__ractx._racd4ee3e4Loop46()
		}) {
			return
		}
		__ractx._racd4ee3e4Post51()
	}
}
