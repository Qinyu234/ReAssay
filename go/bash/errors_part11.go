package bash

func (__ractx *_ra435c110dCtx) _ra435c110dCase8() {
	if __ractx._ra435c110dCase2() {
		__ractx._ra435c110dCaseBody3()
		return
	} else {
		__ractx._ra435c110dCase7()
	}
}
func (__ractx *_ra435c110dCtx) _ra435c110dSwitch1() {
	__ractx._ra435c110dCase8()
}
func (__ractx *_ra435c110dCtx) _ra435c110dCase10() bool {
	return _ra435c110dAny(func() bool {
		return __ractx.t3 == '_'
	}, func() bool {
		return __ractx.t3 == '-'
	}, func() bool {
		return __ractx.t3 == '.'
	}, func() bool {
		return __ractx.t3 == '/'
	}, func() bool {
		return __ractx.t3 == '\\'
	})
}
func (__ractx *_ra435c110dCtx) _ra435c110dCaseBody11() {
	{
		__ractx.t1 = true
		panic(_ra435c110dReturn)
	}
}
func (__ractx *_ra435c110dCtx) _ra435c110dSwitchEnd12() {
}
func (__ractx *_ra435c110dCtx) _ra435c110dCase13() {
	if __ractx._ra435c110dCase10() {
		__ractx._ra435c110dCaseBody11()
		return
	} else {
		__ractx._ra435c110dSwitchEnd12()
	}
}
func (__ractx *_ra435c110dCtx) _ra435c110dSwitch9() {
	__ractx.t3 = __ractx.v0
	__ractx._ra435c110dCase13()
}
func (__ractx *_ra435c110dCtx) execute() {
	__ractx._ra435c110dSwitch1()
	__ractx._ra435c110dSwitch9()
	{
		__ractx.t1 = false
		panic(_ra435c110dReturn)
	}
}

var _ra435c110dReturn = &struct{}{}

type _ra435c110dLoop struct {
	id        int
	breakLoop bool
}

func _ra435c110dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra435c110dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra435c110dReturn {
		panic(value)
	}
}
func _ra435c110dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra435c110dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra435c110dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra435c110dLoop)
	if !_ra435c110dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra435c110dLoopMatches(signal _ra435c110dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
