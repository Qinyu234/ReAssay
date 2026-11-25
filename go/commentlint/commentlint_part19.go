package commentlint

func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142CaseBody28() {
	__ractx._ra6e5d2142Step29()
	__ractx._ra6e5d2142For30()
	__ractx._ra6e5d2142Step34()
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Step36() {
	__ractx.v4++
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142SwitchDefault35() {
	__ractx._ra6e5d2142Step36()
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Case37() {
	if __ractx._ra6e5d2142Case27() {
		__ractx._ra6e5d2142CaseBody28()
		return
	} else {
		__ractx._ra6e5d2142SwitchDefault35()
	}
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Case38() {
	if __ractx._ra6e5d2142Case24() {
		__ractx._ra6e5d2142CaseBody25()
		return
	} else {
		__ractx._ra6e5d2142Case37()
	}
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Switch23() {
	__ractx.t8 = __ractx.v1[__ractx.v4]
	__ractx._ra6e5d2142Case38()
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142Loop5() {
	__ractx._ra6e5d2142If6()
	__ractx._ra6e5d2142Switch23()
}
func (__ractx *_ra6e5d2142Ctx) _ra6e5d2142For2() {
	__ractx._ra6e5d2142Init3()
	for __ractx._ra6e5d2142Cond4() {
		if _ra6e5d2142RunLoop(1, func() {
			__ractx._ra6e5d2142Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_ra6e5d2142Ctx) execute() {
	__ractx._ra6e5d2142Step1()
	__ractx._ra6e5d2142For2()
	{
		__ractx.t2 = __ractx.v3
		panic(_ra6e5d2142Return)
	}
}

var _ra6e5d2142Return = &struct{}{}

type _ra6e5d2142Loop struct {
	id        int
	breakLoop bool
}

func _ra6e5d2142RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6e5d2142RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6e5d2142Return {
		panic(value)
	}
}
func _ra6e5d2142RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6e5d2142RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6e5d2142RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6e5d2142Loop)
	if !_ra6e5d2142LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6e5d2142LoopMatches(signal _ra6e5d2142Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
