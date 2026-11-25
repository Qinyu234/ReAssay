package scheduler

func (__ractx *_ra555f4affCtx) _ra555f4affRangeValue5() {
	__ractx.t7 = __ractx.v1
}
func (__ractx *_ra555f4affCtx) _ra555f4affCond8() bool {
	return _raAny(func() bool {
		return __ractx.v3 == "*"
	}, func() bool {
		return __ractx.v4 == "*"
	}, func() bool {
		return __ractx.v3 == __ractx.v4
	})
}
func (__ractx *_ra555f4affCtx) _ra555f4affThen9() {
	{
		__ractx.t2 = true
		panic(_ra555f4affReturn)
	}
}
func (__ractx *_ra555f4affCtx) _ra555f4affIf7() {
	if __ractx._ra555f4affCond8() {
		__ractx._ra555f4affThen9()
	}
}
func (__ractx *_ra555f4affCtx) _ra555f4affLoop6() {
	__ractx._ra555f4affIf7()
}
func (__ractx *_ra555f4affCtx) _ra555f4affRange4() {
	__ractx._ra555f4affRangeValue5()
	for _, __ractx.v4 = range __ractx.t7 {
		if _ra555f4affRunLoop(2, func() {
			__ractx._ra555f4affLoop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra555f4affCtx) _ra555f4affLoop3() {
	__ractx._ra555f4affRange4()
}
func (__ractx *_ra555f4affCtx) _ra555f4affRange1() {
	__ractx._ra555f4affRangeValue2()
	for _, __ractx.v3 = range __ractx.t6 {
		if _ra555f4affRunLoop(1, func() {
			__ractx._ra555f4affLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra555f4affCtx) execute() {
	__ractx._ra555f4affRange1()
	{
		__ractx.t2 = false
		panic(_ra555f4affReturn)
	}
}

var _ra555f4affReturn = &struct{}{}

type _ra555f4affLoop struct {
	id        int
	breakLoop bool
}

func _ra555f4affRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra555f4affRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra555f4affReturn {
		panic(value)
	}
}
func _ra555f4affRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra555f4affRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra555f4affRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra555f4affLoop)
	if !_ra555f4affLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra555f4affLoopMatches(signal _ra555f4affLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
