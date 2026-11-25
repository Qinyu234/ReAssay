package modelserver

func (__ractx *_ra31c94ff4Ctx) _ra31c94ff4Cond5() bool {
	return __ractx.v4.ID != __ractx.v2.ID
}
func (__ractx *_ra31c94ff4Ctx) _ra31c94ff4Then6() {
	panic(_ra31c94ff4Loop{id: 1, breakLoop: false})
}
func (__ractx *_ra31c94ff4Ctx) _ra31c94ff4If4() {
	if __ractx._ra31c94ff4Cond5() {
		__ractx._ra31c94ff4Then6()
	}
}
func (__ractx *_ra31c94ff4Ctx) _ra31c94ff4Cond8() bool {
	return sameEvent(__ractx.v4, __ractx.v2)
}
func (__ractx *_ra31c94ff4Ctx) _ra31c94ff4Then9() {
	{
		__ractx.t3 = nil
		panic(_ra31c94ff4Return)
	}
}
func (__ractx *_ra31c94ff4Ctx) _ra31c94ff4If7() {
	if __ractx._ra31c94ff4Cond8() {
		__ractx._ra31c94ff4Then9()
	}
}
func (__ractx *_ra31c94ff4Ctx) _ra31c94ff4Loop3() {
	__ractx._ra31c94ff4If4()
	__ractx._ra31c94ff4If7()
	{
		__ractx.t3 = fail(errConflict, "event id %s is already used for different content", __ractx.v2.ID)
		panic(_ra31c94ff4Return)
	}
}
func (__ractx *_ra31c94ff4Ctx) _ra31c94ff4Range1() {
	__ractx._ra31c94ff4RangeValue2()
	for _, __ractx.v4 = range __ractx.t6 {
		if _ra31c94ff4RunLoop(1, func() {
			__ractx._ra31c94ff4Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra31c94ff4Ctx) execute() {
	__ractx._ra31c94ff4Range1()
	{
		__ractx.t3 = __ractx.v0.Append(__ractx.v1, __ractx.v2)
		panic(_ra31c94ff4Return)
	}
}

var _ra31c94ff4Return = &struct{}{}

type _ra31c94ff4Loop struct {
	id        int
	breakLoop bool
}

func _ra31c94ff4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra31c94ff4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra31c94ff4Return {
		panic(value)
	}
}
func _ra31c94ff4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra31c94ff4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra31c94ff4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra31c94ff4Loop)
	if !_ra31c94ff4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra31c94ff4LoopMatches(signal _ra31c94ff4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
