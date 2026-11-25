package world

func (__ractx *_ra243ca226Ctx) _ra243ca226CaseBody13() {
	__ractx._ra243ca226Step14()
	__ractx._ra243ca226If15()
}
func (__ractx *_ra243ca226Ctx) _ra243ca226SwitchEnd18() {
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Case19() {
	if __ractx._ra243ca226Case12() {
		__ractx._ra243ca226CaseBody13()
		return
	} else {
		__ractx._ra243ca226SwitchEnd18()
	}
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Case20() {
	if __ractx._ra243ca226Case6() {
		__ractx._ra243ca226CaseBody7()
		return
	} else {
		__ractx._ra243ca226Case19()
	}
}
func (__ractx *_ra243ca226Ctx) _ra243ca226Switch5() {
	__ractx.t7 = __ractx.v0.Kind
	__ractx._ra243ca226Case20()
}
func (__ractx *_ra243ca226Ctx) execute() {
	__ractx._ra243ca226Step1()
	__ractx._ra243ca226If2()
	{
		__ractx.v5 = *new([]byte)
	}
	__ractx._ra243ca226Switch5()
	{
		__ractx.t2 = __ractx.v1.WriteBytes(__ractx.v0.Path, __ractx.v5)
		panic(_ra243ca226Return)
	}
}

var _ra243ca226Return = &struct{}{}

type _ra243ca226Loop struct {
	id        int
	breakLoop bool
}

func _ra243ca226RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra243ca226RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra243ca226Return {
		panic(value)
	}
}
func _ra243ca226RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra243ca226RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra243ca226RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra243ca226Loop)
	if !_ra243ca226LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra243ca226LoopMatches(signal _ra243ca226Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra243ca226All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra243ca226Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
