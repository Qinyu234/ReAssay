package world

func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Cond19() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Step21() {
	__ractx.v0.Fatalf("read: %v", __ractx.v6)
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Then20() {
	__ractx._ra5c6ebb38Step21()
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38If18() {
	if __ractx._ra5c6ebb38Cond19() {
		__ractx._ra5c6ebb38Then20()
	}
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Cond23() bool {
	return __ractx.v5 != "new"
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Step25() {
	__ractx.v0.Fatalf("read = %q", __ractx.v5)
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Then24() {
	__ractx._ra5c6ebb38Step25()
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38If22() {
	if __ractx._ra5c6ebb38Cond23() {
		__ractx._ra5c6ebb38Then24()
	}
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Cond27() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38IfInit28() {
	__ractx.v7 = __ractx.v1.Unhide("a.txt")
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Step30() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Then29() {
	__ractx._ra5c6ebb38Step30()
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38If26() {
	__ractx._ra5c6ebb38IfInit28()
	if __ractx._ra5c6ebb38Cond27() {
		__ractx._ra5c6ebb38Then29()
	}
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Step31() {
	__ractx.v5, _ = __ractx.v1.Read("a.txt")
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Cond33() bool {
	return __ractx.v5 != "new"
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Step35() {
	__ractx.v0.Fatalf("unhide resurrected old bytes: %q", __ractx.v5)
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38Then34() {
	__ractx._ra5c6ebb38Step35()
}
func (__ractx *_ra5c6ebb38Ctx) _ra5c6ebb38If32() {
	if __ractx._ra5c6ebb38Cond33() {
		__ractx._ra5c6ebb38Then34()
	}
}
func (__ractx *_ra5c6ebb38Ctx) execute() {
	__ractx._ra5c6ebb38Step1()
	__ractx._ra5c6ebb38If2()
	__ractx._ra5c6ebb38If7()
	__ractx._ra5c6ebb38If12()
	__ractx._ra5c6ebb38Step17()
	__ractx._ra5c6ebb38If18()
	__ractx._ra5c6ebb38If22()
	__ractx._ra5c6ebb38If26()
	__ractx._ra5c6ebb38Step31()
	__ractx._ra5c6ebb38If32()
}

var _ra5c6ebb38Return = &struct{}{}

type _ra5c6ebb38Loop struct {
	id        int
	breakLoop bool
}
