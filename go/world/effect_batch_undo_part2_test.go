package world

import "strings"

func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond18() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step20() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then19() {
	__ractx._ra4e8c64c7Step20()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If17() {
	if __ractx._ra4e8c64c7Cond18() {
		__ractx._ra4e8c64c7Then19()
	}
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond22() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7IfInit23() {
	_, __ractx.v7 = __ractx.v2.Append("write a.txt", []Pair{__ractx.v6})
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step25() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then24() {
	__ractx._ra4e8c64c7Step25()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If21() {
	__ractx._ra4e8c64c7IfInit23()
	if __ractx._ra4e8c64c7Cond22() {
		__ractx._ra4e8c64c7Then24()
	}
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step26() {
	__ractx.v8, __ractx.v3 = __ractx.v1.Read("a.txt")
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond28() bool {
	return __ractx.v3 != nil
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step30() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then29() {
	__ractx._ra4e8c64c7Step30()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If27() {
	if __ractx._ra4e8c64c7Cond28() {
		__ractx._ra4e8c64c7Then29()
	}
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond32() bool {
	return __ractx.v9 == nil
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7IfInit33() {
	_, __ractx.v9 = __ractx.v2.UndoN(__ractx.v1, 2)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step35() {
	__ractx.v0.Fatal("undoing two records hit an effect record without reporting an error")
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then34() {
	__ractx._ra4e8c64c7Step35()
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7If31() {
	__ractx._ra4e8c64c7IfInit33()
	if __ractx._ra4e8c64c7Cond32() {
		__ractx._ra4e8c64c7Then34()
		return
	} else {
		__ractx._ra4e8c64c7Else36()
	}
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Cond38() bool {
	return !strings.Contains(__ractx.v9.Error(), "git -C . reset --hard head-old")
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Step40() {
	__ractx.v0.Fatalf("rejection message does not provide the compensation command:\n%s", __ractx.v9)
}
func (__ractx *_ra4e8c64c7Ctx) _ra4e8c64c7Then39() {
	__ractx._ra4e8c64c7Step40()
}
