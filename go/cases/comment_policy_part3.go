package cases

func (__ractx *_raa7396654Ctx) _raa7396654Case6() bool {
	return __ractx.v0 >= '\uf900' && __ractx.v0 <= '\ufaff'
}
func (__ractx *_raa7396654Ctx) _raa7396654CaseBody7() {
	{
		__ractx.t1 = true
		panic(_raa7396654Return)
	}
}
func (__ractx *_raa7396654Ctx) _raa7396654Case8() bool {
	return __ractx.v0 >= '\U00020000' && __ractx.v0 <= '\U000323af'
}
func (__ractx *_raa7396654Ctx) _raa7396654CaseBody9() {
	{
		__ractx.t1 = true
		panic(_raa7396654Return)
	}
}
func (__ractx *_raa7396654Ctx) _raa7396654SwitchEnd10() {
}
func (__ractx *_raa7396654Ctx) _raa7396654Case11() {
	if __ractx._raa7396654Case8() {
		__ractx._raa7396654CaseBody9()
		return
	} else {
		__ractx._raa7396654SwitchEnd10()
	}
}
func (__ractx *_raa7396654Ctx) _raa7396654Case12() {
	if __ractx._raa7396654Case6() {
		__ractx._raa7396654CaseBody7()
		return
	} else {
		__ractx._raa7396654Case11()
	}
}
func (__ractx *_raa7396654Ctx) _raa7396654Case13() {
	if __ractx._raa7396654Case4() {
		__ractx._raa7396654CaseBody5()
		return
	} else {
		__ractx._raa7396654Case12()
	}
}
func (__ractx *_raa7396654Ctx) _raa7396654Case14() {
	if __ractx._raa7396654Case2() {
		__ractx._raa7396654CaseBody3()
		return
	} else {
		__ractx._raa7396654Case13()
	}
}
func (__ractx *_raa7396654Ctx) _raa7396654Switch1() {
	__ractx._raa7396654Case14()
}
func (__ractx *_raa7396654Ctx) execute() {
	__ractx._raa7396654Switch1()
	{
		__ractx.t1 = false
		panic(_raa7396654Return)
	}
}

var _raa7396654Return = &struct{}{}

type _raa7396654Loop struct {
	id        int
	breakLoop bool
}

func _raa7396654RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raa7396654RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raa7396654Return {
		panic(value)
	}
}
func _raa7396654RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raa7396654RecoverLoop(id, recover())
	}()
	fn()
	return
}
