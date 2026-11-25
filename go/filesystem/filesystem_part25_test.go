package filesystem

func (__ractx *_ra495ccb5fCtx) _ra495ccb5fIf3() {
	__ractx._ra495ccb5fIfInit5()
	if __ractx._ra495ccb5fCond4() {
		__ractx._ra495ccb5fThen6()
	}
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fCond9() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fIfInit10() {
	_, __ractx.v5 = __ractx.v3.Undo(__ractx.v2)
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fStep12() {
	__ractx.v0.Fatalf("undo: %v", __ractx.v5)
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fThen11() {
	__ractx._ra495ccb5fStep12()
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fIf8() {
	__ractx._ra495ccb5fIfInit10()
	if __ractx._ra495ccb5fCond9() {
		__ractx._ra495ccb5fThen11()
	}
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fCond14() bool {
	return __ractx.v6 != "b\n"
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fIfInit15() {
	__ractx.v6 = readFile(__ractx.v0, __ractx.v2, "b.txt")
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fStep17() {
	__ractx.v0.Fatalf("after undo: %q", __ractx.v6)
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fThen16() {
	__ractx._ra495ccb5fStep17()
}
func (__ractx *_ra495ccb5fCtx) _ra495ccb5fIf13() {
	__ractx._ra495ccb5fIfInit15()
	if __ractx._ra495ccb5fCond14() {
		__ractx._ra495ccb5fThen16()
	}
}
func (__ractx *_ra495ccb5fCtx) execute() {
	__ractx._ra495ccb5fStep1()
	__ractx._ra495ccb5fStep2()
	__ractx._ra495ccb5fIf3()
	__ractx._ra495ccb5fIf8()
	__ractx._ra495ccb5fIf13()
}

var _ra495ccb5fReturn = &struct{}{}

type _ra495ccb5fLoop struct {
	id        int
	breakLoop bool
}

func _ra495ccb5fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra495ccb5fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra495ccb5fReturn {
		panic(value)
	}
}
func _ra495ccb5fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra495ccb5fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra495ccb5fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra495ccb5fLoop)
	if !_ra495ccb5fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra495ccb5fLoopMatches(signal _ra495ccb5fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
