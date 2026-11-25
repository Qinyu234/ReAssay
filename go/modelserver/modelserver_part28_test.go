package modelserver_test

func (__ractx *_ra53581c9dCtx) _ra53581c9dIf11() {
	__ractx._ra53581c9dIfInit13()
	if __ractx._ra53581c9dCond12() {
		__ractx._ra53581c9dThen14()
	}
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dCond17() bool {
	return __ractx.v4["ok"] != true || __ractx.v4["seats"].(float64) != 3
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dStep19() {
	__ractx.v0.Fatalf("health = %+v", __ractx.v4)
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dThen18() {
	__ractx._ra53581c9dStep19()
}
func (__ractx *_ra53581c9dCtx) _ra53581c9dIf16() {
	if __ractx._ra53581c9dCond17() {
		__ractx._ra53581c9dThen18()
	}
}
func (__ractx *_ra53581c9dCtx) execute() {
	__ractx._ra53581c9dStep1()
	__ractx._ra53581c9dStep2()
	__ractx._ra53581c9dIf3()
	{
		deferFn := __ractx.v2.Body.Close
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._ra53581c9dIf7()
	{
		__ractx.v4 = *new(map[string]any)
	}
	__ractx._ra53581c9dIf11()
	__ractx._ra53581c9dIf16()
}

var _ra53581c9dReturn = &struct{}{}

type _ra53581c9dLoop struct {
	id        int
	breakLoop bool
}

func _ra53581c9dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra53581c9dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra53581c9dReturn {
		panic(value)
	}
}
func _ra53581c9dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra53581c9dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra53581c9dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra53581c9dLoop)
	if !_ra53581c9dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra53581c9dLoopMatches(signal _ra53581c9dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra53581c9dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra53581c9dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
