package agent

func (__ractx *_ra2e8af91dCtx) _ra2e8af91dStep8() {
	__ractx.v0.Errorf("schema for %s is not valid JSON: %v", __ractx.v1.Name, __ractx.v3)
}
func (__ractx *_ra2e8af91dCtx) _ra2e8af91dThen7() {
	__ractx._ra2e8af91dStep8()
	panic(_ra2e8af91dLoop{id: 1, breakLoop: false})
}
func (__ractx *_ra2e8af91dCtx) _ra2e8af91dIf4() {
	__ractx._ra2e8af91dIfInit6()
	if __ractx._ra2e8af91dCond5() {
		__ractx._ra2e8af91dThen7()
	}
}
func (__ractx *_ra2e8af91dCtx) _ra2e8af91dCond10() bool {
	return __ractx.v2["type"] != "object"
}
func (__ractx *_ra2e8af91dCtx) _ra2e8af91dStep12() {
	__ractx.v0.Errorf("schema type for %s = %v, want object", __ractx.v1.Name, __ractx.v2["type"])
}
func (__ractx *_ra2e8af91dCtx) _ra2e8af91dThen11() {
	__ractx._ra2e8af91dStep12()
}
func (__ractx *_ra2e8af91dCtx) _ra2e8af91dIf9() {
	if __ractx._ra2e8af91dCond10() {
		__ractx._ra2e8af91dThen11()
	}
}
func (__ractx *_ra2e8af91dCtx) _ra2e8af91dLoop3() {
	{
		__ractx.v2 = *new(map[string]any)
	}
	__ractx._ra2e8af91dIf4()
	__ractx._ra2e8af91dIf9()
}
func (__ractx *_ra2e8af91dCtx) _ra2e8af91dRange1() {
	__ractx._ra2e8af91dRangeValue2()
	for _, __ractx.v1 = range __ractx.t5 {
		if _ra2e8af91dRunLoop(1, func() {
			__ractx._ra2e8af91dLoop3()
		}) {
			return
		}
	}
}
func (__ractx *_ra2e8af91dCtx) execute() {
	__ractx._ra2e8af91dRange1()
}

var _ra2e8af91dReturn = &struct{}{}

type _ra2e8af91dLoop struct {
	id        int
	breakLoop bool
}

func _ra2e8af91dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra2e8af91dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2e8af91dReturn {
		panic(value)
	}
}
func _ra2e8af91dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2e8af91dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2e8af91dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2e8af91dLoop)
	if !_ra2e8af91dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2e8af91dLoopMatches(signal _ra2e8af91dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
