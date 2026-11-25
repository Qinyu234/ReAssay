package world

func (__ractx *_ra527a0139Ctx) _ra527a0139Then16() {
	{
		__ractx.t8, __ractx.t9 = Record{}, __ractx.v14
		panic(_ra527a0139Return)
	}
}
func (__ractx *_ra527a0139Ctx) _ra527a0139If13() {
	__ractx._ra527a0139IfInit15()
	if __ractx._ra527a0139Cond14() {
		__ractx._ra527a0139Then16()
	}
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Cond18() bool {
	return __ractx.v15 != nil
}
func (__ractx *_ra527a0139Ctx) _ra527a0139IfInit19() {
	__ractx.v15 = __ractx.v13.Sync()
}
func (__ractx *_ra527a0139Ctx) _ra527a0139Then20() {
	{
		__ractx.t8, __ractx.t9 = Record{}, __ractx.v15
		panic(_ra527a0139Return)
	}
}
func (__ractx *_ra527a0139Ctx) _ra527a0139If17() {
	__ractx._ra527a0139IfInit19()
	if __ractx._ra527a0139Cond18() {
		__ractx._ra527a0139Then20()
	}
}
func (__ractx *_ra527a0139Ctx) execute() {
	__ractx._ra527a0139Step1()
	__ractx._ra527a0139If2()
	__ractx._ra527a0139Step5()
	__ractx._ra527a0139If6()
	__ractx._ra527a0139Step9()
	__ractx._ra527a0139If10()
	{
		deferFn := __ractx.v13.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra527a0139If13()
	__ractx._ra527a0139If17()
	{
		__ractx.t8, __ractx.t9 = __ractx.v10, nil
		panic(_ra527a0139Return)
	}
}

var _ra527a0139Return = &struct{}{}

type _ra527a0139Loop struct {
	id        int
	breakLoop bool
}

func _ra527a0139RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra527a0139RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra527a0139Return {
		panic(value)
	}
}
func _ra527a0139RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra527a0139RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra527a0139RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra527a0139Loop)
	if !_ra527a0139LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra527a0139LoopMatches(signal _ra527a0139Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
