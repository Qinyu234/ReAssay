package modelserver_test

func (__ractx *_radc1cb55aCtx) _radc1cb55aStep4() {
	__ractx.v0.concurrent++
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aCond6() bool {
	return __ractx.v0.concurrent > __ractx.v0.maxConcurrent
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep8() {
	__ractx.v0.maxConcurrent = __ractx.v0.concurrent
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aThen7() {
	__ractx._radc1cb55aStep8()
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aIf5() {
	if __ractx._radc1cb55aCond6() {
		__ractx._radc1cb55aThen7()
	}
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep9() {
	__ractx.v0.auth = __ractx.v2.Header.Get("Authorization")
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep10() {
	__ractx.v0.traceparent = __ractx.v2.Header.Get("traceparent")
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep11() {
	__ractx.v0.model = __ractx.v1.Model
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep12() {
	__ractx.v0.maxTokens = __ractx.v1.MaxTokens
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep13() {
	__ractx.v0.temperature = nil
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aCond15() bool {
	return __ractx.v1.Temperature != nil
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep17() {
	__ractx.v7 = *__ractx.v1.Temperature
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep18() {
	__ractx.v0.temperature = &__ractx.v7
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aThen16() {
	__ractx._radc1cb55aStep17()
	__ractx._radc1cb55aStep18()
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aIf14() {
	if __ractx._radc1cb55aCond15() {
		__ractx._radc1cb55aThen16()
	}
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep19() {
	__ractx.v0.tools = make([]string, 0, len(__ractx.v1.Tools))
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aRangeValue21() {
	__ractx.t10 = __ractx.v1.Tools
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aStep23() {
	__ractx.v0.tools = append(__ractx.v0.tools, __ractx.v8.Function.Name)
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aLoop22() {
	__ractx._radc1cb55aStep23()
}
func (__ractx *_radc1cb55aCtx) _radc1cb55aRange20() {
	__ractx._radc1cb55aRangeValue21()
	for _, __ractx.v8 = range __ractx.t10 {
		if _radc1cb55aRunLoop(1, func() {
			__ractx._radc1cb55aLoop22()
		}) {
			return
		}
	}
}
