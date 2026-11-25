package modelserver_test

func (__ractx *_raafe7ace6Ctx) _raafe7ace6Case41() bool {
	return __ractx.t29 == "model.chat"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step43() {
	__ractx.v11 = &__ractx.v10[__ractx.v13]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6CaseBody42() {
	__ractx._raafe7ace6Step43()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Case44() bool {
	return __ractx.t29 == "modelserver.http"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step46() {
	__ractx.v12 = &__ractx.v10[__ractx.v13]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6CaseBody45() {
	__ractx._raafe7ace6Step46()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6SwitchEnd47() {
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Case48() {
	if __ractx._raafe7ace6Case44() {
		__ractx._raafe7ace6CaseBody45()
		return
	} else {
		__ractx._raafe7ace6SwitchEnd47()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Case49() {
	if __ractx._raafe7ace6Case41() {
		__ractx._raafe7ace6CaseBody42()
		return
	} else {
		__ractx._raafe7ace6Case48()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Switch40() {
	__ractx.t29 = __ractx.v10[__ractx.v13].Name
	__ractx._raafe7ace6Case49()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Loop39() {
	__ractx._raafe7ace6Switch40()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Range37() {
	__ractx._raafe7ace6RangeValue38()
	for __ractx.v13 = range __ractx.t28 {
		if _raafe7ace6RunLoop(1, func() {
			__ractx._raafe7ace6Loop39()
		}) {
			return
		}
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond51() bool {
	return __ractx.v11 == nil || __ractx.v12 == nil
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step53() {
	__ractx.v0.Fatalf("the trace is missing model.chat or modelserver.http: %+v", __ractx.v10)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then52() {
	__ractx._raafe7ace6Step53()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If50() {
	if __ractx._raafe7ace6Cond51() {
		__ractx._raafe7ace6Then52()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond55() bool {
	return __ractx.v11.TraceID != __ractx.v12.TraceID || __ractx.v11.ParentSpanID != __ractx.v12.SpanID
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step57() {
	__ractx.v0.Errorf("model.chat (%s,%s,%s) is not under modelserver.http (%s,%s)",
		__ractx.v11.TraceID, __ractx.v11.SpanID, __ractx.v11.ParentSpanID, __ractx.v12.TraceID, __ractx.v12.SpanID)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then56() {
	__ractx._raafe7ace6Step57()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If54() {
	if __ractx._raafe7ace6Cond55() {
		__ractx._raafe7ace6Then56()
	}
}
