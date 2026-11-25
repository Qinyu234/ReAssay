package persona

func (__ractx *_ra98387108Ctx) _ra98387108If4() {
	__ractx._ra98387108IfInit6()
	if __ractx._ra98387108Cond5() {
		__ractx._ra98387108Then7()
	}
}
func (__ractx *_ra98387108Ctx) _ra98387108Step9() {
	__ractx.v5, __ractx.v6 = Open(__ractx.v2)
}
func (__ractx *_ra98387108Ctx) _ra98387108Cond11() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra98387108Ctx) _ra98387108Step13() {
	__ractx.v0.Fatalf("reopen: %v", __ractx.v6)
}
func (__ractx *_ra98387108Ctx) _ra98387108Then12() {
	__ractx._ra98387108Step13()
}
func (__ractx *_ra98387108Ctx) _ra98387108If10() {
	if __ractx._ra98387108Cond11() {
		__ractx._ra98387108Then12()
	}
}
func (__ractx *_ra98387108Ctx) _ra98387108Step14() {
	__ractx.v7, __ractx.v6 = __ractx.v5.Skill("persisted", 0)
}
func (__ractx *_ra98387108Ctx) _ra98387108Cond16() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra98387108Ctx) _ra98387108Step18() {
	__ractx.v0.Fatalf("read: %v", __ractx.v6)
}
func (__ractx *_ra98387108Ctx) _ra98387108Then17() {
	__ractx._ra98387108Step18()
}
func (__ractx *_ra98387108Ctx) _ra98387108If15() {
	if __ractx._ra98387108Cond16() {
		__ractx._ra98387108Then17()
	}
}
func (__ractx *_ra98387108Ctx) _ra98387108Cond20() bool {
	return _raAny(func() bool {
		return __ractx.v7.Revision != 1
	}, func() bool {
		return len(__ractx.v7.Tools) != 2
	}, func() bool {
		return __ractx.v7.Tools[1] != "edit"
	})
}
func (__ractx *_ra98387108Ctx) _ra98387108Step22() {
	__ractx.v0.Fatalf("persisted content = %+v", __ractx.v7)
}
func (__ractx *_ra98387108Ctx) _ra98387108Then21() {
	__ractx._ra98387108Step22()
}
func (__ractx *_ra98387108Ctx) _ra98387108If19() {
	if __ractx._ra98387108Cond20() {
		__ractx._ra98387108Then21()
	}
}
func (__ractx *_ra98387108Ctx) execute() {
	__ractx._ra98387108Step1()
	__ractx._ra98387108Step2()
	__ractx._ra98387108Step3()
	__ractx._ra98387108If4()
	__ractx._ra98387108Step9()
	__ractx._ra98387108If10()
	__ractx._ra98387108Step14()
	__ractx._ra98387108If15()
	__ractx._ra98387108If19()
}

var _ra98387108Return = &struct{}{}

type _ra98387108Loop struct {
	id        int
	breakLoop bool
}

func _ra98387108RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra98387108RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra98387108Return {
		panic(value)
	}
}
