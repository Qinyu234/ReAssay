package world

func (__ractx *_ra2542259cCtx) _ra2542259cCase34() {
	if __ractx._ra2542259cCase6() {
		__ractx._ra2542259cCaseBody7()
		return
	} else {
		__ractx._ra2542259cCase33()
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cSwitch5() {
	__ractx.t11 = __ractx.v0.Kind
	__ractx._ra2542259cCase34()
}
func (__ractx *_ra2542259cCtx) _ra2542259cCond36() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra2542259cCtx) _ra2542259cThen37() {
	{
		__ractx.t2 = __ractx.v4
		panic(_ra2542259cReturn)
	}
}
func (__ractx *_ra2542259cCtx) _ra2542259cIf35() {
	if __ractx._ra2542259cCond36() {
		__ractx._ra2542259cThen37()
	}
}
func (__ractx *_ra2542259cCtx) execute() {
	__ractx._ra2542259cStep1()
	__ractx._ra2542259cIf2()
	{
		__ractx.v5 = *new([]byte)
	}
	__ractx._ra2542259cSwitch5()
	__ractx._ra2542259cIf35()
	{
		__ractx.t2 = __ractx.v1.WriteBytes(__ractx.v0.Path, __ractx.v5)
		panic(_ra2542259cReturn)
	}
}

var _ra2542259cReturn = &struct{}{}

type _ra2542259cLoop struct {
	id        int
	breakLoop bool
}

func _ra2542259cRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2542259cRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2542259cReturn {
		panic(value)
	}
}
func _ra2542259cRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2542259cRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2542259cRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2542259cLoop)
	if !_ra2542259cLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2542259cLoopMatches(signal _ra2542259cLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2542259cAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2542259cAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
