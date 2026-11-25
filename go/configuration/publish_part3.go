package configuration

func (__ractx *_ra171f944bCtx) execute() {
	__ractx._ra171f944bStep1()
	{
		deferFn := __ractx.v0.mu.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra171f944bStep2()
	__ractx._ra171f944bIf3()
	__ractx._ra171f944bIf6()
	__ractx._ra171f944bIf9()
	__ractx._ra171f944bStep13()
	__ractx._ra171f944bIf14()
	__ractx._ra171f944bStep18()
	__ractx._ra171f944bStep19()
	__ractx._ra171f944bRange20()
	__ractx._ra171f944bStep24()
	__ractx._ra171f944bIf25()
	{
		__ractx.t5, __ractx.t6, __ractx.t7 = __ractx.v14.Configuration,
			cloneRevision(__ractx.v14.Revisions[len(__ractx.v14.Revisions)-1]), nil
		panic(_ra171f944bReturn)
	}
}

var _ra171f944bReturn = &struct{}{}

type _ra171f944bLoop struct {
	id        int
	breakLoop bool
}

func _ra171f944bRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra171f944bRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra171f944bReturn {
		panic(value)
	}
}
func _ra171f944bRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra171f944bRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra171f944bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra171f944bLoop)
	if !_ra171f944bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra171f944bLoopMatches(signal _ra171f944bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra171f944bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra171f944bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
