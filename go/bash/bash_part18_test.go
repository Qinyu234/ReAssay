package bash

func (__ractx *_ra7371aca5Ctx) _ra7371aca5Cond18() bool {
	return __ractx.v9 != nil
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step20() {
	__ractx.v0.Fatalf("%s: %v", __ractx.v6.Text, __ractx.v9)
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Then19() {
	__ractx._ra7371aca5Step20()
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5If17() {
	if __ractx._ra7371aca5Cond18() {
		__ractx._ra7371aca5Then19()
	}
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Cond22() bool {
	return __ractx.v7 != 0
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step24() {
	__ractx.v0.Fatalf("%s: exit = %d", __ractx.v6.Text, __ractx.v7)
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Then23() {
	__ractx._ra7371aca5Step24()
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5If21() {
	if __ractx._ra7371aca5Cond22() {
		__ractx._ra7371aca5Then23()
	}
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step25() {
	__ractx.v5 = __ractx.v8
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Loop15() {
	__ractx._ra7371aca5Step16()
	__ractx._ra7371aca5If17()
	__ractx._ra7371aca5If21()
	__ractx._ra7371aca5Step25()
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Range13() {
	__ractx._ra7371aca5RangeValue14()
	for _, __ractx.v6 = range __ractx.t12 {
		if _ra7371aca5RunLoop(1, func() {
			__ractx._ra7371aca5Loop15()
		}) {
			return
		}
	}
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step26() {
	__ractx.v10, __ractx.v2 = __ractx.v1.Read("a/b")
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Cond28() bool {
	return __ractx.v2 != nil || __ractx.v10 != "x\n"
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Step30() {
	__ractx.v0.Fatalf("a/b = %q, %v", __ractx.v10, __ractx.v2)
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5Then29() {
	__ractx._ra7371aca5Step30()
}
func (__ractx *_ra7371aca5Ctx) _ra7371aca5If27() {
	if __ractx._ra7371aca5Cond28() {
		__ractx._ra7371aca5Then29()
	}
}
func (__ractx *_ra7371aca5Ctx) execute() {
	__ractx._ra7371aca5Step1()
	__ractx._ra7371aca5If2()
	__ractx._ra7371aca5Step6()
	__ractx._ra7371aca5If7()
	__ractx._ra7371aca5Step11()
	__ractx._ra7371aca5Step12()
	__ractx._ra7371aca5Range13()
	__ractx._ra7371aca5Step26()
	__ractx._ra7371aca5If27()
}

var _ra7371aca5Return = &struct{}{}

type _ra7371aca5Loop struct {
	id        int
	breakLoop bool
}
