package telemetry

func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Step15() {
	__ractx.v6 = attributeText(__ractx.v0)
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5SwitchDefault14() {
	__ractx._ra30ecd8b5Step15()
	{
		__ractx.t1 = otlpValue{StringValue: &__ractx.v6}
		panic(_ra30ecd8b5Return)
	}
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Case16() {
	if __ractx._ra30ecd8b5Case11() {
		__ractx._ra30ecd8b5CaseBody12()
		return
	} else {
		__ractx._ra30ecd8b5SwitchDefault14()
	}
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Case17() {
	if __ractx._ra30ecd8b5Case8() {
		__ractx._ra30ecd8b5CaseBody9()
		return
	} else {
		__ractx._ra30ecd8b5Case16()
	}
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Case18() {
	if __ractx._ra30ecd8b5Case5() {
		__ractx._ra30ecd8b5CaseBody6()
		return
	} else {
		__ractx._ra30ecd8b5Case17()
	}
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Case19() {
	if __ractx._ra30ecd8b5Case2() {
		__ractx._ra30ecd8b5CaseBody3()
		return
	} else {
		__ractx._ra30ecd8b5Case18()
	}
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Switch1() {
	__ractx.t8 = __ractx.v0.Type()
	__ractx._ra30ecd8b5Case19()
}
func (__ractx *_ra30ecd8b5Ctx) execute() {
	__ractx._ra30ecd8b5Switch1()
}

var _ra30ecd8b5Return = &struct{}{}

type _ra30ecd8b5Loop struct {
	id        int
	breakLoop bool
}

func _ra30ecd8b5RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra30ecd8b5RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra30ecd8b5Return {
		panic(value)
	}
}
func _ra30ecd8b5RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra30ecd8b5RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra30ecd8b5RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra30ecd8b5Loop)
	if !_ra30ecd8b5LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra30ecd8b5LoopMatches(signal _ra30ecd8b5Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
