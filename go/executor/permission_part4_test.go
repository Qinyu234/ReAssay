package executor

func (__ractx *_ra7a76d10aCtx) _ra7a76d10aIf4() {
	if __ractx._ra7a76d10aCond5() {
		__ractx._ra7a76d10aThen6()
	}
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aCond9() bool {
	return __ractx.v3.Digest() != __ractx.v1.Digest()
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aStep11() {
	__ractx.v0.Fatal("static capability was modified")
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aThen10() {
	__ractx._ra7a76d10aStep11()
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aIf8() {
	if __ractx._ra7a76d10aCond9() {
		__ractx._ra7a76d10aThen10()
	}
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aCond13() bool {
	return __ractx.v3.Delegate()
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aStep15() {
	__ractx.v0.Fatal("a static capability must not gain delegate out of nowhere")
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aThen14() {
	__ractx._ra7a76d10aStep15()
}
func (__ractx *_ra7a76d10aCtx) _ra7a76d10aIf12() {
	if __ractx._ra7a76d10aCond13() {
		__ractx._ra7a76d10aThen14()
	}
}
func (__ractx *_ra7a76d10aCtx) execute() {
	__ractx._ra7a76d10aStep1()
	__ractx._ra7a76d10aStep2()
	__ractx._ra7a76d10aStep3()
	__ractx._ra7a76d10aIf4()
	__ractx._ra7a76d10aIf8()
	__ractx._ra7a76d10aIf12()
}

var _ra7a76d10aReturn = &struct{}{}

type _ra7a76d10aLoop struct {
	id        int
	breakLoop bool
}

func _ra7a76d10aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7a76d10aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7a76d10aReturn {
		panic(value)
	}
}
func _ra7a76d10aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7a76d10aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7a76d10aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7a76d10aLoop)
	if !_ra7a76d10aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7a76d10aLoopMatches(signal _ra7a76d10aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7a76d10aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
