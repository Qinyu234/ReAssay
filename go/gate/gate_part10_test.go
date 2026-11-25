package gate

func (__ractx *_raf8625f78Ctx) _raf8625f78If32() {
	if __ractx._raf8625f78Cond33() {
		__ractx._raf8625f78Then34()
		return
	} else {
		__ractx._raf8625f78Else36()
	}
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Step37() {
	__ractx.v0.Logf("%s: import direction OK (reassay/*: %v)", __ractx.v3.pkg, __ractx.v6)
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Else36() {
	__ractx._raf8625f78Step37()
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Loop5() {
	__ractx._raf8625f78Step6()
	__ractx._raf8625f78Step7()
	{
		__ractx.v6 = *new([]string)
		__ractx.v7 = *new([]string)
	}
	__ractx._raf8625f78Range8()
	__ractx._raf8625f78If32()
}
func (__ractx *_raf8625f78Ctx) _raf8625f78Range3() {
	__ractx._raf8625f78RangeValue4()
	for _, __ractx.v3 = range __ractx.t10 {
		if _raf8625f78RunLoop(1, func() {
			__ractx._raf8625f78Loop5()
		}) {
			return
		}
	}
}
func (__ractx *_raf8625f78Ctx) execute() {
	__ractx._raf8625f78Step1()
	__ractx._raf8625f78Step2()
	__ractx._raf8625f78Range3()
}

var _raf8625f78Return = &struct{}{}

type _raf8625f78Loop struct {
	id        int
	breakLoop bool
}

func _raf8625f78RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf8625f78RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf8625f78Return {
		panic(value)
	}
}
func _raf8625f78RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf8625f78RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf8625f78RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf8625f78Loop)
	if !_raf8625f78LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf8625f78LoopMatches(signal _raf8625f78Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf8625f78All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raf8625f78Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
