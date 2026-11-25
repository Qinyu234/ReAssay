package bash

func (__ractx *_ra85bc878eCtx) _ra85bc878eRange15() {
	__ractx._ra85bc878eRangeValue16()
	for _, __ractx.v6 = range __ractx.t9 {
		if _ra85bc878eRunLoop(3, func() {
			__ractx._ra85bc878eLoop17()
		}) {
			return
		}
	}
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eLoop14() {
	__ractx._ra85bc878eRange15()
}
func (__ractx *_ra85bc878eCtx) _ra85bc878ePost21() {
	__ractx.v5 += 2
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eFor11() {
	__ractx._ra85bc878eInit12()
	for __ractx._ra85bc878eCond13() {
		if _ra85bc878eRunLoop(2, func() {
			__ractx._ra85bc878eLoop14()
		}) {
			return
		}
		__ractx._ra85bc878ePost21()
	}
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eLoop6() {
	__ractx._ra85bc878eIf7()
	__ractx._ra85bc878eStep10()
	__ractx._ra85bc878eFor11()
}
func (__ractx *_ra85bc878eCtx) _ra85bc878eRange4() {
	__ractx._ra85bc878eRangeValue5()
	for _, __ractx.v3 = range __ractx.t8 {
		if _ra85bc878eRunLoop(1, func() {
			__ractx._ra85bc878eLoop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra85bc878eCtx) execute() {
	__ractx._ra85bc878eIf1()
	__ractx._ra85bc878eRange4()
	{
		__ractx.t2 = false
		panic(_ra85bc878eReturn)
	}
}

var _ra85bc878eReturn = &struct{}{}

type _ra85bc878eLoop struct {
	id        int
	breakLoop bool
}

func _ra85bc878eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra85bc878eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra85bc878eReturn {
		panic(value)
	}
}
func _ra85bc878eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra85bc878eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra85bc878eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra85bc878eLoop)
	if !_ra85bc878eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra85bc878eLoopMatches(signal _ra85bc878eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
