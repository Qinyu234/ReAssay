package world

func (__ractx *_raf8757be2Ctx) _raf8757be2CaseBody4() {
	{
		__ractx.t1 = true
		panic(_raf8757be2Return)
	}
}
func (__ractx *_raf8757be2Ctx) _raf8757be2SwitchEnd5() {
}
func (__ractx *_raf8757be2Ctx) _raf8757be2Case6() {
	if __ractx._raf8757be2Case3() {
		__ractx._raf8757be2CaseBody4()
		return
	} else {
		__ractx._raf8757be2SwitchEnd5()
	}
}
func (__ractx *_raf8757be2Ctx) _raf8757be2Switch2() {
	__ractx.t6 = __ractx.v3
	__ractx._raf8757be2Case6()
}
func (__ractx *_raf8757be2Ctx) _raf8757be2Cond8() bool {
	return len(__ractx.v3) == 4
}
func (__ractx *_raf8757be2Ctx) _raf8757be2Step10() {
	__ractx.v4 = __ractx.v3[:3]
}
func (__ractx *_raf8757be2Ctx) _raf8757be2Cond12() bool {
	return _raAll(func() bool {
		return (__ractx.v4 == "COM" || __ractx.v4 == "LPT")
	}, func() bool {
		return __ractx.v3[3] >= '1'
	}, func() bool {
		return __ractx.v3[3] <= '9'
	})
}
func (__ractx *_raf8757be2Ctx) _raf8757be2Then13() {
	{
		__ractx.t1 = true
		panic(_raf8757be2Return)
	}
}
func (__ractx *_raf8757be2Ctx) _raf8757be2If11() {
	if __ractx._raf8757be2Cond12() {
		__ractx._raf8757be2Then13()
	}
}
func (__ractx *_raf8757be2Ctx) _raf8757be2Then9() {
	__ractx._raf8757be2Step10()
	__ractx._raf8757be2If11()
}
func (__ractx *_raf8757be2Ctx) _raf8757be2If7() {
	if __ractx._raf8757be2Cond8() {
		__ractx._raf8757be2Then9()
	}
}
func (__ractx *_raf8757be2Ctx) execute() {
	__ractx._raf8757be2Step1()
	__ractx._raf8757be2Switch2()
	__ractx._raf8757be2If7()
	{
		__ractx.t1 = false
		panic(_raf8757be2Return)
	}
}

var _raf8757be2Return = &struct{}{}

type _raf8757be2Loop struct {
	id        int
	breakLoop bool
}

func _raf8757be2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf8757be2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf8757be2Return {
		panic(value)
	}
}
func _raf8757be2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf8757be2RecoverLoop(id, recover())
	}()
	fn()
	return
}
