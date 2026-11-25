package world

import (
	"os"
	"path/filepath"
)

func (__ractx *_rafe68e93aCtx) _rafe68e93aThen17() {
	{
		__ractx.v2 = __ractx.v2
		panic(_rafe68e93aReturn)
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIf14() {
	__ractx._rafe68e93aIfInit16()
	if __ractx._rafe68e93aCond15() {
		__ractx._rafe68e93aThen17()
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aCond19() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIfInit20() {
	__ractx.v2 = os.Chmod(__ractx.v4, 0o644)
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aThen21() {
	{
		__ractx.v2 = __ractx.v2
		panic(_rafe68e93aReturn)
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIf18() {
	__ractx._rafe68e93aIfInit20()
	if __ractx._rafe68e93aCond19() {
		__ractx._rafe68e93aThen21()
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aCond23() bool {
	return __ractx.v2 != nil
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIfInit24() {
	__ractx.v2 = replaceFile(__ractx.v4, __ractx.v0)
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aThen25() {
	{
		__ractx.v2 = __ractx.v2
		panic(_rafe68e93aReturn)
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIf22() {
	__ractx._rafe68e93aIfInit24()
	if __ractx._rafe68e93aCond23() {
		__ractx._rafe68e93aThen25()
	}
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aCond27() bool {
	return __ractx.v6 == nil
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIfInit28() {
	__ractx.v5, __ractx.v6 = os.Open(filepath.Dir(__ractx.v0))
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aStep30() {
	__ractx.v5.Sync()
	__ractx.v5.Close()
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aThen29() {
	__ractx._rafe68e93aStep30()
}
func (__ractx *_rafe68e93aCtx) _rafe68e93aIf26() {
	__ractx._rafe68e93aIfInit28()
	if __ractx._rafe68e93aCond27() {
		__ractx._rafe68e93aThen29()
	}
}
