package cases

func (__ractx *_rae0147404Ctx) _rae0147404Range4() {
	__ractx._rae0147404RangeValue5()
	for _, __ractx.v3 = range __ractx.t6 {
		if _rae0147404RunLoop(2, func() {
			__ractx._rae0147404Loop6()
		}) {
			return
		}
	}
}
func (__ractx *_rae0147404Ctx) _rae0147404Loop3() {
	__ractx._rae0147404Range4()
}
func (__ractx *_rae0147404Ctx) _rae0147404Range1() {
	__ractx._rae0147404RangeValue2()
	for _, __ractx.v2 = range __ractx.t5 {
		if _rae0147404RunLoop(1, func() {
			__ractx._rae0147404Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_rae0147404Ctx) execute() {
	__ractx._rae0147404Range1()
	{
		__ractx.t1 = false
		panic(_rae0147404Return)
	}
}

var _rae0147404Return = &struct{}{}

type _rae0147404Loop struct {
	id        int
	breakLoop bool
}

func _rae0147404RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae0147404RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae0147404Return {
		panic(value)
	}
}
func _rae0147404RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae0147404RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae0147404RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae0147404Loop)
	if !_rae0147404LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae0147404LoopMatches(signal _rae0147404Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae0147404All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae0147404Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
