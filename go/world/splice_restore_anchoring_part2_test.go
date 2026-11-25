package world

func (__ractx *_racfad897Ctx) _racfad897IfInit19() {
	__ractx.v7 = __ractx.v1.WriteBytes("p", []byte("zz-aXYc"))
}
func (__ractx *_racfad897Ctx) _racfad897Step21() {
	__ractx.v0.Fatal(__ractx.v7)
}
func (__ractx *_racfad897Ctx) _racfad897Then20() {
	__ractx._racfad897Step21()
}
func (__ractx *_racfad897Ctx) _racfad897If17() {
	__ractx._racfad897IfInit19()
	if __ractx._racfad897Cond18() {
		__ractx._racfad897Then20()
	}
}
func (__ractx *_racfad897Ctx) _racfad897Cond23() bool {
	return __ractx.v8 != nil
}
func (__ractx *_racfad897Ctx) _racfad897IfInit24() {
	__ractx.v8 = __ractx.v4.Apply(__ractx.v1)
}
func (__ractx *_racfad897Ctx) _racfad897Step26() {
	__ractx.v0.Fatalf("inverse: %v", __ractx.v8)
}
func (__ractx *_racfad897Ctx) _racfad897Then25() {
	__ractx._racfad897Step26()
}
func (__ractx *_racfad897Ctx) _racfad897If22() {
	__ractx._racfad897IfInit24()
	if __ractx._racfad897Cond23() {
		__ractx._racfad897Then25()
	}
}
func (__ractx *_racfad897Ctx) _racfad897Step27() {
	__ractx.v9, __ractx.v5 = __ractx.v1.ReadBytes("p")
}
func (__ractx *_racfad897Ctx) _racfad897Cond29() bool {
	return __ractx.v5 != nil
}
func (__ractx *_racfad897Ctx) _racfad897Step31() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_racfad897Ctx) _racfad897Then30() {
	__ractx._racfad897Step31()
}
func (__ractx *_racfad897Ctx) _racfad897If28() {
	if __ractx._racfad897Cond29() {
		__ractx._racfad897Then30()
	}
}
func (__ractx *_racfad897Ctx) _racfad897Cond33() bool {
	return string(__ractx.v9) != "zz-abc"
}
func (__ractx *_racfad897Ctx) _racfad897Step35() {
	__ractx.v0.Fatalf("content anchoring landed in the wrong place: %q", __ractx.v9)
}
func (__ractx *_racfad897Ctx) _racfad897Then34() {
	__ractx._racfad897Step35()
}
func (__ractx *_racfad897Ctx) _racfad897If32() {
	if __ractx._racfad897Cond33() {
		__ractx._racfad897Then34()
	}
}
func (__ractx *_racfad897Ctx) execute() {
	__ractx._racfad897Step1()
	__ractx._racfad897If2()
	__ractx._racfad897Step7()
	__ractx._racfad897If8()
	__ractx._racfad897If12()
	__ractx._racfad897If17()
	__ractx._racfad897If22()
	__ractx._racfad897Step27()
	__ractx._racfad897If28()
	__ractx._racfad897If32()
}

var _racfad897Return = &struct{}{}

type _racfad897Loop struct {
	id        int
	breakLoop bool
}
