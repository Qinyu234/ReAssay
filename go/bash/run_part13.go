package bash

func (__ractx *_ra7d67df8Ctx) _ra7d67df8Step70() {
	__ractx.v7.src, __ractx.v7.dst = __ractx.v24, __ractx.v26
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8CaseBody61() {
	__ractx._ra7d67df8Step62()
	__ractx._ra7d67df8If63()
	__ractx._ra7d67df8Step66()
	__ractx._ra7d67df8If67()
	__ractx._ra7d67df8Step70()
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case71() bool {
	return __ractx.t28 == stepPipe
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8CaseBody72() {
	{
		__ractx.t5, __ractx.t6 = &__ractx.v7, nil
		panic(_ra7d67df8Return)
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8SwitchEnd73() {
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case74() {
	if __ractx._ra7d67df8Case71() {
		__ractx._ra7d67df8CaseBody72()
		return
	} else {
		__ractx._ra7d67df8SwitchEnd73()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case75() {
	if __ractx._ra7d67df8Case60() {
		__ractx._ra7d67df8CaseBody61()
		return
	} else {
		__ractx._ra7d67df8Case74()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case76() {
	if __ractx._ra7d67df8Case49() {
		__ractx._ra7d67df8CaseBody50()
		return
	} else {
		__ractx._ra7d67df8Case75()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case77() {
	if __ractx._ra7d67df8Case42() {
		__ractx._ra7d67df8CaseBody43()
		return
	} else {
		__ractx._ra7d67df8Case76()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case78() {
	if __ractx._ra7d67df8Case35() {
		__ractx._ra7d67df8CaseBody36()
		return
	} else {
		__ractx._ra7d67df8Case77()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case79() {
	if __ractx._ra7d67df8Case17() {
		__ractx._ra7d67df8CaseBody18()
		return
	} else {
		__ractx._ra7d67df8Case78()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case80() {
	if __ractx._ra7d67df8Case6() {
		__ractx._ra7d67df8CaseBody7()
		return
	} else {
		__ractx._ra7d67df8Case79()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Case81() {
	if __ractx._ra7d67df8Case4() {
		__ractx._ra7d67df8CaseBody5()
		return
	} else {
		__ractx._ra7d67df8Case80()
	}
}
func (__ractx *_ra7d67df8Ctx) _ra7d67df8Switch3() {
	__ractx.t28 = __ractx.v1.kind
	__ractx._ra7d67df8Case81()
}
