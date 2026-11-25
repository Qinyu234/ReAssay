package bash

func (__ractx *_ra30eca9dCtx) _ra30eca9dThen9() {
	{
		__ractx.t1 = false
		panic(_ra30eca9dReturn)
	}
}
func (__ractx *_ra30eca9dCtx) _ra30eca9dIf7() {
	if __ractx._ra30eca9dCond8() {
		__ractx._ra30eca9dThen9()
	}
}
func (__ractx *_ra30eca9dCtx) _ra30eca9dLoop6() {
	__ractx._ra30eca9dIf7()
}
func (__ractx *_ra30eca9dCtx) _ra30eca9dRange4() {
	__ractx._ra30eca9dRangeValue5()
	for _, __ractx.v2 = range __ractx.t4 {
		if _ra30eca9dRunLoop(1, func() {
			__ractx._ra30eca9dLoop6()
		}) {
			return
		}
	}
}
func (__ractx *_ra30eca9dCtx) execute() {
	__ractx._ra30eca9dIf1()
	__ractx._ra30eca9dRange4()
	{
		__ractx.t1 = true
		panic(_ra30eca9dReturn)
	}
}

var _ra30eca9dReturn = &struct{}{}

type _ra30eca9dLoop struct {
	id        int
	breakLoop bool
}

func _ra30eca9dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra30eca9dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra30eca9dReturn {
		panic(value)
	}
}
func _ra30eca9dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra30eca9dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra30eca9dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra30eca9dLoop)
	if !_ra30eca9dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra30eca9dLoopMatches(signal _ra30eca9dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra30eca9dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra30eca9dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}

type Kind int
