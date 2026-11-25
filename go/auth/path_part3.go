package auth

func (__ractx *_ra3a226d17Ctx) _ra3a226d17Range20() {
	__ractx._ra3a226d17RangeValue21()
	for _, __ractx.v4 = range __ractx.t6 {
		if _ra3a226d17RunLoop(1, func() {
			__ractx._ra3a226d17Loop22()
		}) {
			return
		}
	}
}
func (__ractx *_ra3a226d17Ctx) execute() {
	__ractx._ra3a226d17If1()
	__ractx._ra3a226d17If4()
	__ractx._ra3a226d17If7()
	__ractx._ra3a226d17If10()
	__ractx._ra3a226d17If13()
	__ractx._ra3a226d17If16()
	__ractx._ra3a226d17Step19()
	__ractx._ra3a226d17Range20()
	{
		__ractx.t1, __ractx.t2 = __ractx.v3, nil
		panic(_ra3a226d17Return)
	}
}

var _ra3a226d17Return = &struct{}{}

type _ra3a226d17Loop struct {
	id        int
	breakLoop bool
}

func _ra3a226d17RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3a226d17RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3a226d17Return {
		panic(value)
	}
}
func _ra3a226d17RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra3a226d17RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra3a226d17RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra3a226d17Loop)
	if !_ra3a226d17LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra3a226d17LoopMatches(signal _ra3a226d17Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra3a226d17All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra3a226d17Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
