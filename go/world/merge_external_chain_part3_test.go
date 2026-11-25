package world

import "bytes"

func (__ractx *_rab0520a13Ctx) _rab0520a13If36() {
	__ractx._rab0520a13IfInit38()
	if __ractx._rab0520a13Cond37() {
		__ractx._rab0520a13Then39()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond42() bool {
	return __ractx.v11 != nil
}
func (__ractx *_rab0520a13Ctx) _rab0520a13IfInit43() {
	_, __ractx.v11 = __ractx.v2.Undo(__ractx.v1)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step45() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v11)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then44() {
	__ractx._rab0520a13Step45()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If41() {
	__ractx._rab0520a13IfInit43()
	if __ractx._rab0520a13Cond42() {
		__ractx._rab0520a13Then44()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step46() {
	__ractx.v12, __ractx.v3 = __ractx.v1.ReadBytes("code.txt")
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond48() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step50() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then49() {
	__ractx._rab0520a13Step50()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If47() {
	if __ractx._rab0520a13Cond48() {
		__ractx._rab0520a13Then49()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond52() bool {
	return !bytes.Equal(__ractx.v12, __ractx.v4)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step54() {
	__ractx.v0.Fatalf("after undo via the chain = %q, want %q", __ractx.v12, __ractx.v4)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then53() {
	__ractx._rab0520a13Step54()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If51() {
	if __ractx._rab0520a13Cond52() {
		__ractx._rab0520a13Then53()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step55() {
	__ractx.v13, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond57() bool {
	return __ractx.v3 != nil
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step59() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Then58() {
	__ractx._rab0520a13Step59()
}
func (__ractx *_rab0520a13Ctx) _rab0520a13If56() {
	if __ractx._rab0520a13Cond57() {
		__ractx._rab0520a13Then58()
	}
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Cond61() bool {
	return len(__ractx.v13) != 2
}
func (__ractx *_rab0520a13Ctx) _rab0520a13Step63() {
	__ractx.v0.Fatalf("chain has %d records, want 2", len(__ractx.v13))
}
