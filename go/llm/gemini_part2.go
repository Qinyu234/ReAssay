package llm

func (__ractx *_ra6b7d942aCtx) _ra6b7d942aCond16() bool {
	return __ractx.v0.MaxTokens != 0 || __ractx.v0.Temperature != nil
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aStep18() {
	__ractx.v5.GenerationConfig = &geminiConfig{MaxOutputTokens: __ractx.v0.MaxTokens, Temperature: __ractx.v0.Temperature}
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aThen17() {
	__ractx._ra6b7d942aStep18()
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aIf15() {
	if __ractx._ra6b7d942aCond16() {
		__ractx._ra6b7d942aThen17()
	}
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aStep19() {
	__ractx.v8, __ractx.v9 = marshal(__ractx.v5)
	__ractx.v10 = "/models/" + __ractx.v0.Model + ":generateContent"
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aCond21() bool {
	return __ractx.v1
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aStep23() {
	__ractx.v10 = "/models/" + __ractx.v0.Model + ":streamGenerateContent?alt=sse"
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aThen22() {
	__ractx._ra6b7d942aStep23()
}
func (__ractx *_ra6b7d942aCtx) _ra6b7d942aIf20() {
	if __ractx._ra6b7d942aCond21() {
		__ractx._ra6b7d942aThen22()
	}
}
func (__ractx *_ra6b7d942aCtx) execute() {
	__ractx._ra6b7d942aStep1()
	__ractx._ra6b7d942aIf2()
	__ractx._ra6b7d942aRange6()
	__ractx._ra6b7d942aIf15()
	__ractx._ra6b7d942aStep19()
	__ractx._ra6b7d942aIf20()
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = __ractx.v8, __ractx.v10, __ractx.v9
		panic(_ra6b7d942aReturn)
	}
}

var _ra6b7d942aReturn = &struct{}{}

type _ra6b7d942aLoop struct {
	id        int
	breakLoop bool
}

func _ra6b7d942aRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra6b7d942aRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra6b7d942aReturn {
		panic(value)
	}
}
func _ra6b7d942aRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra6b7d942aRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra6b7d942aRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra6b7d942aLoop)
	if !_ra6b7d942aLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra6b7d942aLoopMatches(signal _ra6b7d942aLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra6b7d942aAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
