package world

func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4Cond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4Then4() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v6
		panic(_rac9d9e6e4Return)
	}
}
func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4If2() {
	if __ractx._rac9d9e6e4Cond3() {
		__ractx._rac9d9e6e4Then4()
	}
}
func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4Step5() {
	__ractx.v7, __ractx.v6 = TextLines(__ractx.v2)
}
func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4Cond7() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4Then8() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v6
		panic(_rac9d9e6e4Return)
	}
}
func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4If6() {
	if __ractx._rac9d9e6e4Cond7() {
		__ractx._rac9d9e6e4Then8()
	}
}
func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4Step9() {
	__ractx.v8, __ractx.v6 = __ractx.v5.Insert(__ractx.v1, __ractx.v7)
}
func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4Cond11() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4Then12() {
	{
		__ractx.t3, __ractx.t4 = nil, __ractx.v6
		panic(_rac9d9e6e4Return)
	}
}
func (__ractx *_rac9d9e6e4Ctx) _rac9d9e6e4If10() {
	if __ractx._rac9d9e6e4Cond11() {
		__ractx._rac9d9e6e4Then12()
	}
}
func (__ractx *_rac9d9e6e4Ctx) execute() {
	__ractx._rac9d9e6e4Step1()
	__ractx._rac9d9e6e4If2()
	__ractx._rac9d9e6e4Step5()
	__ractx._rac9d9e6e4If6()
	__ractx._rac9d9e6e4Step9()
	__ractx._rac9d9e6e4If10()
	{
		__ractx.t3, __ractx.t4 = __ractx.v8.Render(), nil
		panic(_rac9d9e6e4Return)
	}
}

var _rac9d9e6e4Return = &struct{}{}

type _rac9d9e6e4Loop struct {
	id        int
	breakLoop bool
}

func _rac9d9e6e4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rac9d9e6e4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rac9d9e6e4Return {
		panic(value)
	}
}
func _rac9d9e6e4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rac9d9e6e4RecoverLoop(id, recover())
	}()
	fn()
	return
}
