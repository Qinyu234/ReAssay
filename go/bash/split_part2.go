package bash

type _rabcfd54f3Loop struct {
	id        int
	breakLoop bool
}

func _rabcfd54f3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rabcfd54f3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rabcfd54f3Return {
		panic(value)
	}
}
func _rabcfd54f3RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rabcfd54f3RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rabcfd54f3RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rabcfd54f3Loop)
	if !_rabcfd54f3LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rabcfd54f3LoopMatches(signal _rabcfd54f3Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rabcfd54f3All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rabcfd54f3Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func isAllDigits(text string) (result1 bool) {
	__ractx := &_ra30eca9dCtx{v0: text}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra30eca9dRecoverReturn(value)
	}()
	defer func() {
		_ra30eca9dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra30eca9dCtx struct {
	v0     string
	t1     bool
	v2     rune
	defers []func()
	t4     string
}

func (__ractx *_ra30eca9dCtx) _ra30eca9dCond2() bool {
	return __ractx.v0 == ""
}
func (__ractx *_ra30eca9dCtx) _ra30eca9dThen3() {
	{
		__ractx.t1 = false
		panic(_ra30eca9dReturn)
	}
}
func (__ractx *_ra30eca9dCtx) _ra30eca9dIf1() {
	if __ractx._ra30eca9dCond2() {
		__ractx._ra30eca9dThen3()
	}
}
func (__ractx *_ra30eca9dCtx) _ra30eca9dRangeValue5() {
	__ractx.t4 = __ractx.v0
}
func (__ractx *_ra30eca9dCtx) _ra30eca9dCond8() bool {
	return __ractx.v2 < '0' || __ractx.v2 > '9'
}
