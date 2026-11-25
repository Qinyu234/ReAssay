package filesystem

func (__ractx *_ra7ce34d2bCtx) _ra7ce34d2bCond3() bool {
	return len(__ractx.v2) > 0 && __ractx.v2[0] == "!"
}
func (__ractx *_ra7ce34d2bCtx) _ra7ce34d2bStep5() {
	__ractx.v2 = __ractx.v2[1:]
}
func (__ractx *_ra7ce34d2bCtx) _ra7ce34d2bThen4() {
	__ractx._ra7ce34d2bStep5()
}
func (__ractx *_ra7ce34d2bCtx) _ra7ce34d2bIf2() {
	if __ractx._ra7ce34d2bCond3() {
		__ractx._ra7ce34d2bThen4()
	}
}
func (__ractx *_ra7ce34d2bCtx) _ra7ce34d2bCond7() bool {
	return len(__ractx.v2) == 0
}
func (__ractx *_ra7ce34d2bCtx) _ra7ce34d2bThen8() {
	{
		__ractx.t1 = "bash"
		panic(_ra7ce34d2bReturn)
	}
}
func (__ractx *_ra7ce34d2bCtx) _ra7ce34d2bIf6() {
	if __ractx._ra7ce34d2bCond7() {
		__ractx._ra7ce34d2bThen8()
	}
}
func (__ractx *_ra7ce34d2bCtx) execute() {
	__ractx._ra7ce34d2bStep1()
	__ractx._ra7ce34d2bIf2()
	__ractx._ra7ce34d2bIf6()
	{
		__ractx.t1 = "bash:" + __ractx.v2[0]
		panic(_ra7ce34d2bReturn)
	}
}

var _ra7ce34d2bReturn = &struct{}{}

type _ra7ce34d2bLoop struct {
	id        int
	breakLoop bool
}

func _ra7ce34d2bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra7ce34d2bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra7ce34d2bReturn {
		panic(value)
	}
}
func _ra7ce34d2bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra7ce34d2bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra7ce34d2bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra7ce34d2bLoop)
	if !_ra7ce34d2bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra7ce34d2bLoopMatches(signal _ra7ce34d2bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra7ce34d2bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra7ce34d2bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
