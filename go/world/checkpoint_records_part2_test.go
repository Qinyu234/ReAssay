package world

import "os"

func (__ractx *_ra660d085Ctx) _ra660d085For7() {
	__ractx._ra660d085Init8()
	for __ractx._ra660d085Cond9() {
		if _ra660d085RunLoop(1, func() {
			__ractx._ra660d085Loop10()
		}) {
			return
		}
		__ractx._ra660d085Post16()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Step17() {
	__ractx.v7, __ractx.v3 = os.OpenFile(__ractx.v2.Path(), os.O_WRONLY|os.O_APPEND, 0o644)
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond19() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra660d085Ctx) _ra660d085Step21() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra660d085Ctx) _ra660d085Then20() {
	__ractx._ra660d085Step21()
}
func (__ractx *_ra660d085Ctx) _ra660d085If18() {
	if __ractx._ra660d085Cond19() {
		__ractx._ra660d085Then20()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond23() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra660d085Ctx) _ra660d085IfInit24() {
	_, __ractx.v8 = __ractx.v7.WriteString(`{"seq":3,"cmd":"half`)
}
func (__ractx *_ra660d085Ctx) _ra660d085Step26() {
	__ractx.v7.Close()
	__ractx.v0.Fatal(__ractx.v8)
}
func (__ractx *_ra660d085Ctx) _ra660d085Then25() {
	__ractx._ra660d085Step26()
}
func (__ractx *_ra660d085Ctx) _ra660d085If22() {
	__ractx._ra660d085IfInit24()
	if __ractx._ra660d085Cond23() {
		__ractx._ra660d085Then25()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond28() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra660d085Ctx) _ra660d085IfInit29() {
	__ractx.v9 = __ractx.v7.Close()
}
func (__ractx *_ra660d085Ctx) _ra660d085Step31() {
	__ractx.v0.Fatal(__ractx.v9)
}
func (__ractx *_ra660d085Ctx) _ra660d085Then30() {
	__ractx._ra660d085Step31()
}
func (__ractx *_ra660d085Ctx) _ra660d085If27() {
	__ractx._ra660d085IfInit29()
	if __ractx._ra660d085Cond28() {
		__ractx._ra660d085Then30()
	}
}
func (__ractx *_ra660d085Ctx) _ra660d085Step32() {
	__ractx.v10, __ractx.v3 = __ractx.v2.Records()
}
func (__ractx *_ra660d085Ctx) _ra660d085Cond34() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra660d085Ctx) _ra660d085Step36() {
	__ractx.v0.Fatalf("Records should not be disrupted by a partial line: %v", __ractx.v3)
}
func (__ractx *_ra660d085Ctx) _ra660d085Then35() {
	__ractx._ra660d085Step36()
}
