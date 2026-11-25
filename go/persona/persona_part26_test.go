package persona

import "os"

func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Then15() {
	__ractx._ra2b2a2c15Step16()
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15If13() {
	if __ractx._ra2b2a2c15Cond14() {
		__ractx._ra2b2a2c15Then15()
	}
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Cond18() bool {
	return __ractx.v5.Prompt == ""
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Step20() {
	__ractx.v0.Fatalf("the old persona content is empty: %+v", __ractx.v5)
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Then19() {
	__ractx._ra2b2a2c15Step20()
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15If17() {
	if __ractx._ra2b2a2c15Cond18() {
		__ractx._ra2b2a2c15Then19()
	}
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Cond22() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15IfInit23() {
	__ractx.v7 = os.Remove(__ractx.v2)
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Step25() {
	__ractx.v0.Fatalf("delete the catalog file: %v", __ractx.v7)
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Then24() {
	__ractx._ra2b2a2c15Step25()
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15If21() {
	__ractx._ra2b2a2c15IfInit23()
	if __ractx._ra2b2a2c15Cond22() {
		__ractx._ra2b2a2c15Then24()
	}
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Cond27() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15IfInit28() {
	__ractx.v8 = __ractx.v1.Reload()
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Step30() {
	__ractx.v0.Fatalf("reloading a missing file should reset instead of erroring: %v", __ractx.v8)
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Then29() {
	__ractx._ra2b2a2c15Step30()
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15If26() {
	__ractx._ra2b2a2c15IfInit28()
	if __ractx._ra2b2a2c15Cond27() {
		__ractx._ra2b2a2c15Then29()
	}
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Cond32() bool {
	return len(__ractx.v1.ListPersonas()) != 0 || len(__ractx.v1.ListSkills()) != 0
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Step34() {
	__ractx.v0.Fatalf("the catalog should be empty after the file goes missing: %+v / %+v",
		__ractx.v1.ListPersonas(), __ractx.v1.ListSkills())
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15Then33() {
	__ractx._ra2b2a2c15Step34()
}
func (__ractx *_ra2b2a2c15Ctx) _ra2b2a2c15If31() {
	if __ractx._ra2b2a2c15Cond32() {
		__ractx._ra2b2a2c15Then33()
	}
}
func (__ractx *_ra2b2a2c15Ctx) execute() {
	__ractx._ra2b2a2c15Step1()
	__ractx._ra2b2a2c15If2()
	__ractx._ra2b2a2c15If7()
	__ractx._ra2b2a2c15Step12()
	__ractx._ra2b2a2c15If13()
	__ractx._ra2b2a2c15If17()
	__ractx._ra2b2a2c15If21()
	__ractx._ra2b2a2c15If26()
	__ractx._ra2b2a2c15If31()
}
