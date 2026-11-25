package filesystem

func (__ractx *_ra4818249eCtx) _ra4818249eCond32() bool {
	return __ractx.v8
}
func (__ractx *_ra4818249eCtx) _ra4818249eStep34() {
	__ractx.v0.Fatal("pending.json remained after the partial-execution rollback")
}
func (__ractx *_ra4818249eCtx) _ra4818249eThen33() {
	__ractx._ra4818249eStep34()
}
func (__ractx *_ra4818249eCtx) _ra4818249eIf31() {
	if __ractx._ra4818249eCond32() {
		__ractx._ra4818249eThen33()
	}
}
func (__ractx *_ra4818249eCtx) _ra4818249eElse30() {
	__ractx._ra4818249eIf31()
}
func (__ractx *_ra4818249eCtx) execute() {
	__ractx._ra4818249eStep1()
	__ractx._ra4818249eStep2()
	__ractx._ra4818249eIf3()
	__ractx._ra4818249eStep7()
	__ractx._ra4818249eIf8()
	__ractx._ra4818249eIf12()
	__ractx._ra4818249eStep16()
	__ractx._ra4818249eIf17()
	__ractx._ra4818249eIf21()
	__ractx._ra4818249eIf25()
}

var _ra4818249eReturn = &struct{}{}

type _ra4818249eLoop struct {
	id        int
	breakLoop bool
}

func _ra4818249eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4818249eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4818249eReturn {
		panic(value)
	}
}
func _ra4818249eRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4818249eRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4818249eRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4818249eLoop)
	if !_ra4818249eLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4818249eLoopMatches(signal _ra4818249eLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4818249eAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4818249eAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
