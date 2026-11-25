package world

func (__ractx *_rab4923fa8Ctx) _rab4923fa8If4() {
	if __ractx._rab4923fa8Cond5() {
		__ractx._rab4923fa8Then6()
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Step15() {
	__ractx.v6, __ractx.v7, __ractx.v8 = __ractx.v1.Blob(__ractx.v0.Pre)
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Cond17() bool {
	return __ractx.v8 != nil
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Then18() {
	{
		__ractx.t2 = __ractx.v8
		panic(_rab4923fa8Return)
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8If16() {
	if __ractx._rab4923fa8Cond17() {
		__ractx._rab4923fa8Then18()
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Cond20() bool {
	return !__ractx.v7
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Then21() {
	{
		__ractx.t2 = ErrNoHidden
		panic(_rab4923fa8Return)
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8If19() {
	if __ractx._rab4923fa8Cond20() {
		__ractx._rab4923fa8Then21()
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Cond23() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8IfInit24() {
	__ractx.v9 = verifyPreImage(__ractx.v6, __ractx.v0)
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8Then25() {
	{
		__ractx.t2 = __ractx.v9
		panic(_rab4923fa8Return)
	}
}
func (__ractx *_rab4923fa8Ctx) _rab4923fa8If22() {
	__ractx._rab4923fa8IfInit24()
	if __ractx._rab4923fa8Cond23() {
		__ractx._rab4923fa8Then25()
	}
}
func (__ractx *_rab4923fa8Ctx) execute() {
	__ractx._rab4923fa8If1()
	__ractx._rab4923fa8If4()
	__ractx._rab4923fa8Step15()
	__ractx._rab4923fa8If16()
	__ractx._rab4923fa8If19()
	__ractx._rab4923fa8If22()
	{
		__ractx.t2 = __ractx.v1.WriteBytes(__ractx.v0.Path, __ractx.v6)
		panic(_rab4923fa8Return)
	}
}

var _rab4923fa8Return = &struct{}{}

type _rab4923fa8Loop struct {
	id        int
	breakLoop bool
}

func _rab4923fa8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab4923fa8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab4923fa8Return {
		panic(value)
	}
}
