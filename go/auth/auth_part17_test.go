package auth

func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cIf3() {
	__ractx._ra8b45cc7cIfInit5()
	if __ractx._ra8b45cc7cCond4() {
		__ractx._ra8b45cc7cThen6()
	}
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cCond9() bool {
	return __ractx.v1.NumField() != 6
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cStep11() {
	__ractx.v0.Errorf("Rights should have 6 fields, got %d", __ractx.v1.NumField())
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cThen10() {
	__ractx._ra8b45cc7cStep11()
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cIf8() {
	if __ractx._ra8b45cc7cCond9() {
		__ractx._ra8b45cc7cThen10()
	}
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cInit13() {
	__ractx.v3 = 0
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cCond14() bool {
	return __ractx.v3 < __ractx.v1.NumField()
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cCond17() bool {
	return __ractx.v1.Field(__ractx.v3).PkgPath == ""
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cStep19() {
	__ractx.v0.Errorf("field %s of Rights is exported", __ractx.v1.Field(__ractx.v3).Name)
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cThen18() {
	__ractx._ra8b45cc7cStep19()
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cIf16() {
	if __ractx._ra8b45cc7cCond17() {
		__ractx._ra8b45cc7cThen18()
	}
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cLoop15() {
	__ractx._ra8b45cc7cIf16()
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cPost20() {
	__ractx.v3++
}
func (__ractx *_ra8b45cc7cCtx) _ra8b45cc7cFor12() {
	__ractx._ra8b45cc7cInit13()
	for __ractx._ra8b45cc7cCond14() {
		if _ra8b45cc7cRunLoop(1, func() {
			__ractx._ra8b45cc7cLoop15()
		}) {
			return
		}
		__ractx._ra8b45cc7cPost20()
	}
}
func (__ractx *_ra8b45cc7cCtx) execute() {
	__ractx._ra8b45cc7cStep1()
	__ractx._ra8b45cc7cStep2()
	__ractx._ra8b45cc7cIf3()
	__ractx._ra8b45cc7cIf8()
	__ractx._ra8b45cc7cFor12()
}

var _ra8b45cc7cReturn = &struct{}{}

type _ra8b45cc7cLoop struct {
	id        int
	breakLoop bool
}

func _ra8b45cc7cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra8b45cc7cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra8b45cc7cReturn {
		panic(value)
	}
}
