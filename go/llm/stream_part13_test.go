package llm

func (__ractx *_raad76629cCtx) _raad76629cCond3() bool {
	return __ractx.v2 != nil
}
func (__ractx *_raad76629cCtx) _raad76629cStep5() {
	__ractx.v0.Fatal(__ractx.v2)
}
func (__ractx *_raad76629cCtx) _raad76629cThen4() {
	__ractx._raad76629cStep5()
}
func (__ractx *_raad76629cCtx) _raad76629cIf2() {
	if __ractx._raad76629cCond3() {
		__ractx._raad76629cThen4()
	}
}
func (__ractx *_raad76629cCtx) _raad76629cCond7() bool {
	return _raAny(func() bool {
		return len(__ractx.v1) != 2
	}, func() bool {
		return __ractx.v1[0].Data != "a"
	}, func() bool {
		return __ractx.v1[1].Data != "b"
	})
}
func (__ractx *_raad76629cCtx) _raad76629cStep9() {
	__ractx.v0.Fatalf("got %+v", __ractx.v1)
}
func (__ractx *_raad76629cCtx) _raad76629cThen8() {
	__ractx._raad76629cStep9()
}
func (__ractx *_raad76629cCtx) _raad76629cIf6() {
	if __ractx._raad76629cCond7() {
		__ractx._raad76629cThen8()
	}
}
func (__ractx *_raad76629cCtx) execute() {
	{
		__ractx.v1 = *new([]sseEvent)
	}
	__ractx._raad76629cStep1()
	__ractx._raad76629cIf2()
	__ractx._raad76629cIf6()
}

var _raad76629cReturn = &struct{}{}

type _raad76629cLoop struct {
	id        int
	breakLoop bool
}

func _raad76629cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raad76629cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raad76629cReturn {
		panic(value)
	}
}
func _raad76629cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raad76629cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raad76629cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raad76629cLoop)
	if !_raad76629cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raad76629cLoopMatches(signal _raad76629cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raad76629cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
