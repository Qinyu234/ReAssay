package scheduler

func (__ractx *_radf54827fCtx) _radf54827fStep9() {
	__ractx.v0.Fatalf("timeout outcome has no timestamps: %+v", __ractx.v1[0])
}
func (__ractx *_radf54827fCtx) _radf54827fThen8() {
	__ractx._radf54827fStep9()
}
func (__ractx *_radf54827fCtx) _radf54827fIf6() {
	if __ractx._radf54827fCond7() {
		__ractx._radf54827fThen8()
	}
}
func (__ractx *_radf54827fCtx) execute() {
	__ractx._radf54827fStep1()
	__ractx._radf54827fIf2()
	__ractx._radf54827fIf6()
}

var _radf54827fReturn = &struct{}{}

type _radf54827fLoop struct {
	id        int
	breakLoop bool
}

func _radf54827fRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _radf54827fRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _radf54827fReturn {
		panic(value)
	}
}
func _radf54827fRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _radf54827fRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _radf54827fRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_radf54827fLoop)
	if !_radf54827fLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _radf54827fLoopMatches(signal _radf54827fLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _radf54827fAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _radf54827fAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
