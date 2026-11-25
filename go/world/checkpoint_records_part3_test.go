package world

import "strings"

func (__ractx *_ra660d085Ctx) _ra660d085If33() {
	if __ractx._ra660d085Cond34() {
		__ractx._ra660d085Then35()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond38() bool {
	return len(__ractx.v10) != 2
}
func (__ractx *_ra660d085Ctx) _ra660d085Step40() {
	__ractx.v0.Fatalf("Records returned %d, want the 2 prefix records", len(__ractx.v10))
}
func (__ractx *_ra660d085Ctx) _ra660d085Then39() {
	__ractx._ra660d085Step40()
}
func (__ractx *_ra660d085Ctx) _ra660d085If37() {
	if __ractx._ra660d085Cond38() {
		__ractx._ra660d085Then39()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Step41() {
	__ractx.v11, __ractx.v3 = __ractx.v2.Head()
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond43() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra660d085Ctx) _ra660d085Step45() {
	__ractx.v0.Fatalf("Head should not be disrupted by a partial line: %v", __ractx.v3)
}
func (__ractx *_ra660d085Ctx) _ra660d085Then44() {
	__ractx._ra660d085Step45()
}
func (__ractx *_ra660d085Ctx) _ra660d085If42() {
	if __ractx._ra660d085Cond43() {
		__ractx._ra660d085Then44()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond47() bool {
	return __ractx.v11 != 2
}
func (__ractx *_ra660d085Ctx) _ra660d085Step49() {
	__ractx.v0.Fatalf("Head = %d, want 2, the seq of the last prefix record", __ractx.v11)
}
func (__ractx *_ra660d085Ctx) _ra660d085Then48() {
	__ractx._ra660d085Step49()
}
func (__ractx *_ra660d085Ctx) _ra660d085If46() {
	if __ractx._ra660d085Cond47() {
		__ractx._ra660d085Then48()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond51() bool {
	return __ractx.v12 == nil || !strings.Contains(__ractx.v12.Error(), "incomplete trailing line")
}
func (__ractx *_ra660d085Ctx) _ra660d085IfInit52() {
	__ractx.v12 = __ractx.v2.Verify()
}
func (__ractx *_ra660d085Ctx) _ra660d085Step54() {
	__ractx.v0.Fatalf("Verify = %v, want rejection of the partial line", __ractx.v12)
}
func (__ractx *_ra660d085Ctx) _ra660d085Then53() {
	__ractx._ra660d085Step54()
}
func (__ractx *_ra660d085Ctx) _ra660d085If50() {
	__ractx._ra660d085IfInit52()
	if __ractx._ra660d085Cond51() {
		__ractx._ra660d085Then53()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond56() bool {
	return __ractx.v13 == nil || !strings.Contains(__ractx.v13.Error(), "incomplete trailing line")
}
func (__ractx *_ra660d085Ctx) _ra660d085IfInit57() {
	_, __ractx.v13 = __ractx.v2.Append("ext", []Pair{__ractx.v4})
}
func (__ractx *_ra660d085Ctx) _ra660d085Step59() {
	__ractx.v0.Fatalf("append = %v, want rejection of the partial line", __ractx.v13)
}
