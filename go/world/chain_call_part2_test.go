package world

func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step20() {
	__ractx.v0.Fatal(__ractx.v3)
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Then19() {
	__ractx._ra6d0ec60Step20()
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60If17() {
	if __ractx._ra6d0ec60Cond18() {
		__ractx._ra6d0ec60Then19()
	}
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step21() {
	__ractx.v7, __ractx.v8, __ractx.v3 = __ractx.v6.Tail()
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Cond23() bool {
	return __ractx.v3 != nil || !__ractx.v8
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step25() {
	__ractx.v0.Fatalf("tail: ok=%v err=%v", __ractx.v8, __ractx.v3)
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Then24() {
	__ractx._ra6d0ec60Step25()
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60If22() {
	if __ractx._ra6d0ec60Cond23() {
		__ractx._ra6d0ec60Then24()
	}
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Cond27() bool {
	return __ractx.v7.Call != "call_1"
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step29() {
	__ractx.v0.Fatalf("call after reopen = %q, want call_1", __ractx.v7.Call)
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Then28() {
	__ractx._ra6d0ec60Step29()
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60If26() {
	if __ractx._ra6d0ec60Cond27() {
		__ractx._ra6d0ec60Then28()
	}
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Cond31() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60IfInit32() {
	__ractx.v9 = __ractx.v6.Verify()
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Step34() {
	__ractx.v0.Fatalf("verify: %v", __ractx.v9)
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60Then33() {
	__ractx._ra6d0ec60Step34()
}
func (__ractx *_ra6d0ec60Ctx) _ra6d0ec60If30() {
	__ractx._ra6d0ec60IfInit32()
	if __ractx._ra6d0ec60Cond31() {
		__ractx._ra6d0ec60Then33()
	}
}
func (__ractx *_ra6d0ec60Ctx) execute() {
	__ractx._ra6d0ec60Step1()
	__ractx._ra6d0ec60If2()
	__ractx._ra6d0ec60Step6()
	__ractx._ra6d0ec60If7()
	__ractx._ra6d0ec60If11()
	__ractx._ra6d0ec60Step16()
	__ractx._ra6d0ec60If17()
	__ractx._ra6d0ec60Step21()
	__ractx._ra6d0ec60If22()
	__ractx._ra6d0ec60If26()
	__ractx._ra6d0ec60If30()
}

var _ra6d0ec60Return = &struct{}{}

type _ra6d0ec60Loop struct {
	id        int
	breakLoop bool
}
