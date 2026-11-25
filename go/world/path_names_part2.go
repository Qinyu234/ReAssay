package world

import (
	"os"
	"strings"
)

func (__ractx *_ra37898e72Ctx) _ra37898e72Step13() {
	__ractx.v0.nameMu.Unlock()
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Cond15() bool {
	return __ractx.v7 != nil && __ractx.v7.modTime.Equal(__ractx.v6)
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Then16() {
	{
		__ractx.t2, __ractx.t3 = __ractx.v7, nil
		panic(_ra37898e72Return)
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72If14() {
	if __ractx._ra37898e72Cond15() {
		__ractx._ra37898e72Then16()
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step17() {
	__ractx.v8, __ractx.v5 = os.ReadDir(__ractx.v1)
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Cond19() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Then20() {
	{
		__ractx.t2, __ractx.t3 = nil, __ractx.v5
		panic(_ra37898e72Return)
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72If18() {
	if __ractx._ra37898e72Cond19() {
		__ractx._ra37898e72Then20()
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step21() {
	__ractx.v9 = &cachedNames{modTime: __ractx.v6,
		exact: make(map[string]struct{}, len(__ractx.v8)), folded: make(map[string]string, len(__ractx.v8))}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72RangeValue23() {
	__ractx.t16 = __ractx.v8
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step25() {
	__ractx.v11 = __ractx.v10.Name()
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step26() {
	__ractx.v9.exact[__ractx.v11] = struct{}{}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step27() {
	__ractx.v12 = strings.ToLower(__ractx.v11)
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Cond29() bool {
	return !__ractx.v13
}
func (__ractx *_ra37898e72Ctx) _ra37898e72IfInit30() {
	_, __ractx.v13 = __ractx.v9.folded[__ractx.v12]
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Step32() {
	__ractx.v9.folded[__ractx.v12] = __ractx.v11
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Then31() {
	__ractx._ra37898e72Step32()
}
func (__ractx *_ra37898e72Ctx) _ra37898e72If28() {
	__ractx._ra37898e72IfInit30()
	if __ractx._ra37898e72Cond29() {
		__ractx._ra37898e72Then31()
	}
}
func (__ractx *_ra37898e72Ctx) _ra37898e72Loop24() {
	__ractx._ra37898e72Step25()
	__ractx._ra37898e72Step26()
	__ractx._ra37898e72Step27()
	__ractx._ra37898e72If28()
}
