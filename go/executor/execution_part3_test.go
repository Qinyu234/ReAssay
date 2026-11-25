package executor

import "os"

func (__ractx *_ra568e53fbCtx) _ra568e53fbCond41() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep43() {
	__ractx.v0.Fatalf("read chain: %v", __ractx.v4)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen42() {
	__ractx._ra568e53fbStep43()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf40() {
	if __ractx._ra568e53fbCond41() {
		__ractx._ra568e53fbThen42()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond45() bool {
	return len(__ractx.v10) != 1 || __ractx.v10[0].Seq != __ractx.v8.Seq
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep47() {
	__ractx.v0.Fatalf("chain records = %+v, execution sequence = %d", __ractx.v10, __ractx.v8.Seq)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen46() {
	__ractx._ra568e53fbStep47()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf44() {
	if __ractx._ra568e53fbCond45() {
		__ractx._ra568e53fbThen46()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond49() bool {
	return __ractx.v3.World().Root() == ""
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep51() {
	__ractx.v0.Fatal("World root is empty")
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen50() {
	__ractx._ra568e53fbStep51()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf48() {
	if __ractx._ra568e53fbCond49() {
		__ractx._ra568e53fbThen50()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep52() {
	__ractx.v11, __ractx.v4 = os.Stat(__ractx.v1)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond54() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep56() {
	__ractx.v0.Fatalf("stat root: %v", __ractx.v4)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen55() {
	__ractx._ra568e53fbStep56()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf53() {
	if __ractx._ra568e53fbCond54() {
		__ractx._ra568e53fbThen55()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep57() {
	__ractx.v12, __ractx.v4 = os.Stat(__ractx.v3.World().Root())
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond59() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbStep61() {
	__ractx.v0.Fatalf("stat World root: %v", __ractx.v4)
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbThen60() {
	__ractx._ra568e53fbStep61()
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbIf58() {
	if __ractx._ra568e53fbCond59() {
		__ractx._ra568e53fbThen60()
	}
}
func (__ractx *_ra568e53fbCtx) _ra568e53fbCond63() bool {
	return !os.SameFile(__ractx.v11, __ractx.v12)
}
