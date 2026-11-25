package hlc

func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase15() {
	if __ractx._ra6da6e77aCase12() {
		__ractx._ra6da6e77aCaseBody13()
		return
	} else {
		__ractx._ra6da6e77aSwitchDefault14()
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase16() {
	if __ractx._ra6da6e77aCase10() {
		__ractx._ra6da6e77aCaseBody11()
		return
	} else {
		__ractx._ra6da6e77aCase15()
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase17() {
	if __ractx._ra6da6e77aCase8() {
		__ractx._ra6da6e77aCaseBody9()
		return
	} else {
		__ractx._ra6da6e77aCase16()
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase18() {
	if __ractx._ra6da6e77aCase6() {
		__ractx._ra6da6e77aCaseBody7()
		return
	} else {
		__ractx._ra6da6e77aCase17()
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase19() {
	if __ractx._ra6da6e77aCase4() {
		__ractx._ra6da6e77aCaseBody5()
		return
	} else {
		__ractx._ra6da6e77aCase18()
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aCase20() {
	if __ractx._ra6da6e77aCase2() {
		__ractx._ra6da6e77aCaseBody3()
		return
	} else {
		__ractx._ra6da6e77aCase19()
	}
}
func (__ractx *_ra6da6e77aCtx) _ra6da6e77aSwitch1() {
	__ractx._ra6da6e77aCase20()
}
func (__ractx *_ra6da6e77aCtx) execute() {
	__ractx._ra6da6e77aSwitch1()
}

var _ra6da6e77aReturn = &struct{}{}

type _ra6da6e77aLoop struct {
	id        int
	breakLoop bool
}

func _ra6da6e77aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6da6e77aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6da6e77aReturn {
		panic(value)
	}
}
func _ra6da6e77aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6da6e77aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6da6e77aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6da6e77aLoop)
	if !_ra6da6e77aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6da6e77aLoopMatches(signal _ra6da6e77aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
