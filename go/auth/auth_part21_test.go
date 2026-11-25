package auth

func (__ractx *_ra43805573Ctx) _ra43805573Cond7() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra43805573Ctx) _ra43805573IfInit8() {
	__ractx.v4 = __ractx.v3.Within(__ractx.v1)
}
func (__ractx *_ra43805573Ctx) _ra43805573Step10() {
	__ractx.v0.Fatalf("an unlimited parent should contain %+v, got: %v", __ractx.v2, __ractx.v4)
}
func (__ractx *_ra43805573Ctx) _ra43805573Then9() {
	__ractx._ra43805573Step10()
}
func (__ractx *_ra43805573Ctx) _ra43805573If6() {
	__ractx._ra43805573IfInit8()
	if __ractx._ra43805573Cond7() {
		__ractx._ra43805573Then9()
	}
}
func (__ractx *_ra43805573Ctx) _ra43805573Step11() {
	__ractx.v5 = mustAttenuate(__ractx.v0, __ractx.v1, __ractx.v3)
}
func (__ractx *_ra43805573Ctx) _ra43805573Cond13() bool {
	return __ractx.v5.MaxBytes() != __ractx.v2.MaxBytes || __ractx.v5.MaxAtoms() != __ractx.v2.MaxAtoms
}
func (__ractx *_ra43805573Ctx) _ra43805573Step15() {
	__ractx.v0.Fatalf("budget was not preserved as-is: got %d/%d", __ractx.v5.MaxBytes(), __ractx.v5.MaxAtoms())
}
func (__ractx *_ra43805573Ctx) _ra43805573Then14() {
	__ractx._ra43805573Step15()
}
func (__ractx *_ra43805573Ctx) _ra43805573If12() {
	if __ractx._ra43805573Cond13() {
		__ractx._ra43805573Then14()
	}
}
func (__ractx *_ra43805573Ctx) _ra43805573Loop4() {
	__ractx._ra43805573Step5()
	__ractx._ra43805573If6()
	__ractx._ra43805573Step11()
	__ractx._ra43805573If12()
}
func (__ractx *_ra43805573Ctx) _ra43805573Range2() {
	__ractx._ra43805573RangeValue3()
	for _, __ractx.v2 = range __ractx.t7 {
		if _ra43805573RunLoop(1, func() {
			__ractx._ra43805573Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra43805573Ctx) execute() {
	__ractx._ra43805573Step1()
	__ractx._ra43805573Range2()
}

var _ra43805573Return = &struct{}{}

type _ra43805573Loop struct {
	id        int
	breakLoop bool
}

func _ra43805573RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra43805573RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra43805573Return {
		panic(value)
	}
}
func _ra43805573RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra43805573RecoverLoop(id, recover())
	}()
	fn()
	return
}
