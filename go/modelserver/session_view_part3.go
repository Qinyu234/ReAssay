package modelserver

func (__ractx *_rafdf2adcaCtx) _rafdf2adcaRangeValue3() {
	__ractx.t7 = __ractx.v0.Events
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaCond6() bool {
	return __ractx.v3.Type != "message"
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaThen7() {
	panic(_rafdf2adcaLoop{id: 1, breakLoop: false})
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaIf5() {
	if __ractx._rafdf2adcaCond6() {
		__ractx._rafdf2adcaThen7()
	}
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaStep8() {
	__ractx.v4 = Message{Role: __ractx.v3.Role, Text: __ractx.v3.Content, ToolCallID: __ractx.v3.ToolCallID}
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaRangeValue10() {
	__ractx.t8 = __ractx.v3.ToolCalls
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaStep12() {
	__ractx.v4.ToolCalls = append(__ractx.v4.ToolCalls,
		ToolCall{ID: __ractx.v5.ID, Name: __ractx.v5.Name, Arguments: __ractx.v5.Arguments})
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaLoop11() {
	__ractx._rafdf2adcaStep12()
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaRange9() {
	__ractx._rafdf2adcaRangeValue10()
	for _, __ractx.v5 = range __ractx.t8 {
		if _rafdf2adcaRunLoop(2, func() {
			__ractx._rafdf2adcaLoop11()
		}) {
			return
		}
	}
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaStep13() {
	__ractx.v2 = append(__ractx.v2, __ractx.v4)
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaLoop4() {
	__ractx._rafdf2adcaIf5()
	__ractx._rafdf2adcaStep8()
	__ractx._rafdf2adcaRange9()
	__ractx._rafdf2adcaStep13()
}
func (__ractx *_rafdf2adcaCtx) _rafdf2adcaRange2() {
	__ractx._rafdf2adcaRangeValue3()
	for _, __ractx.v3 = range __ractx.t7 {
		if _rafdf2adcaRunLoop(1, func() {
			__ractx._rafdf2adcaLoop4()
		}) {
			return
		}
	}
}
func (__ractx *_rafdf2adcaCtx) execute() {
	__ractx._rafdf2adcaStep1()
	__ractx._rafdf2adcaRange2()
	{
		__ractx.t1 = __ractx.v2
		panic(_rafdf2adcaReturn)
	}
}

var _rafdf2adcaReturn = &struct{}{}

type _rafdf2adcaLoop struct {
	id        int
	breakLoop bool
}

func _rafdf2adcaRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafdf2adcaRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafdf2adcaReturn {
		panic(value)
	}
}
func _rafdf2adcaRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rafdf2adcaRecoverLoop(id, recover())
	}()
	fn()
	return
}
