package modelserver

func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8Then11() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v5
		panic(_ra7f71cff8Return)
	}
}
func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8If8() {
	__ractx._ra7f71cff8IfInit10()
	if __ractx._ra7f71cff8Cond9() {
		__ractx._ra7f71cff8Then11()
	}
}
func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8Step12() {
	__ractx.v3 = append(__ractx.v3, toStoreEvent(__ractx.v4))
}
func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8Loop7() {
	__ractx._ra7f71cff8If8()
	__ractx._ra7f71cff8Step12()
}
func (__ractx *_ra7f71cff8Ctx) _ra7f71cff8Range5() {
	__ractx._ra7f71cff8RangeValue6()
	for _, __ractx.v4 = range __ractx.t7 {
		if _ra7f71cff8RunLoop(1, func() {
			__ractx._ra7f71cff8Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra7f71cff8Ctx) execute() {
	__ractx._ra7f71cff8If1()
	__ractx._ra7f71cff8Step4()
	__ractx._ra7f71cff8Range5()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra7f71cff8Return)
	}
}

var _ra7f71cff8Return = &struct{}{}

type _ra7f71cff8Loop struct {
	id        int
	breakLoop bool
}

func _ra7f71cff8RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7f71cff8RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7f71cff8Return {
		panic(value)
	}
}
func _ra7f71cff8RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7f71cff8RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7f71cff8RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7f71cff8Loop)
	if !_ra7f71cff8LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7f71cff8LoopMatches(signal _ra7f71cff8Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7f71cff8All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7f71cff8Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
