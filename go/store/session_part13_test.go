package store

func (__ractx *_raf70f58b2Ctx) _raf70f58b2Then35() {
	__ractx._raf70f58b2Step36()
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2If33() {
	if __ractx._raf70f58b2Cond34() {
		__ractx._raf70f58b2Then35()
	}
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Cond38() bool {
	return len(__ractx.v9.Events) != 1 || __ractx.v9.Events[0].Type != "kill"
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Step40() {
	__ractx.v0.Fatalf("events were still written after kill: %+v", __ractx.v9.Events)
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2Then39() {
	__ractx._raf70f58b2Step40()
}
func (__ractx *_raf70f58b2Ctx) _raf70f58b2If37() {
	if __ractx._raf70f58b2Cond38() {
		__ractx._raf70f58b2Then39()
	}
}
func (__ractx *_raf70f58b2Ctx) execute() {
	__ractx._raf70f58b2Step1()
	{
		deferFn := __ractx.v1.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._raf70f58b2Step2()
	__ractx._raf70f58b2If3()
	__ractx._raf70f58b2Step7()
	__ractx._raf70f58b2If8()
	__ractx._raf70f58b2If12()
	__ractx._raf70f58b2If17()
	__ractx._raf70f58b2If22()
	__ractx._raf70f58b2If27()
	__ractx._raf70f58b2Step32()
	__ractx._raf70f58b2If33()
	__ractx._raf70f58b2If37()
}

var _raf70f58b2Return = &struct{}{}

type _raf70f58b2Loop struct {
	id        int
	breakLoop bool
}

func _raf70f58b2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raf70f58b2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raf70f58b2Return {
		panic(value)
	}
}
func _raf70f58b2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raf70f58b2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raf70f58b2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raf70f58b2Loop)
	if !_raf70f58b2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raf70f58b2LoopMatches(signal _raf70f58b2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raf70f58b2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
