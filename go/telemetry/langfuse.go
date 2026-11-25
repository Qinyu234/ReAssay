package telemetry

func langfuseAttributes(name string, attrs map[string]string) (result1 map[string]string) {
	__ractx := &_ra77b0c0dcCtx{v0: name, v1: attrs}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra77b0c0dcRecoverReturn(value)
	}()
	defer func() {
		_ra77b0c0dcRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra77b0c0dcCtx struct {
	v0     string
	v1     map[string]string
	t2     map[string]string
	v3     map[string]string
	v4     string
	v5     string
	v6     string
	v7     string
	v8     []byte
	v9     error
	defers []func()
	t11    string
}

func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcStep1() {
	__ractx.v3 = make(map[string]string)
	__ractx.v4 = firstNonEmpty(__ractx.v1["session.id"], __ractx.v1["reassay.session_id"])
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCond3() bool {
	return __ractx.v4 != ""
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcStep5() {
	__ractx.v3["langfuse.session.id"] = __ractx.v4
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCond7() bool {
	return __ractx.v1["session.id"] == ""
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcStep9() {
	__ractx.v3["session.id"] = __ractx.v4
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcThen8() {
	__ractx._ra77b0c0dcStep9()
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcIf6() {
	if __ractx._ra77b0c0dcCond7() {
		__ractx._ra77b0c0dcThen8()
	}
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcThen4() {
	__ractx._ra77b0c0dcStep5()
	__ractx._ra77b0c0dcIf6()
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcIf2() {
	if __ractx._ra77b0c0dcCond3() {
		__ractx._ra77b0c0dcThen4()
	}
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCase11() bool {
	return __ractx.t11 == "session.send"
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcStep13() {
	__ractx.v3["langfuse.trace.name"] = "session.send"
	__ractx.v3["langfuse.observation.type"] = "span"
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCaseBody12() {
	__ractx._ra77b0c0dcStep13()
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCase14() bool {
	return __ractx.t11 == "model.chat"
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcStep16() {
	__ractx.v3["langfuse.observation.type"] = "generation"
	__ractx.v3["gen_ai.operation.name"] = "chat"
	__ractx.v5 = firstNonEmpty(__ractx.v1["gen_ai.response.model"],
		__ractx.v1["response.model"], __ractx.v1["gen_ai.request.model"])
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcCond18() bool {
	return __ractx.v5 != ""
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcStep20() {
	__ractx.v3["gen_ai.response.model"] = __ractx.v5
}
func (__ractx *_ra77b0c0dcCtx) _ra77b0c0dcThen19() {
	__ractx._ra77b0c0dcStep20()
}
