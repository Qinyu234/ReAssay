package modelserver_test

func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond59() bool {
	return __ractx.v12.ParentSpanID != ""
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step61() {
	__ractx.v0.Errorf("modelserver.http should be the root, parentSpanId = %q", __ractx.v12.ParentSpanID)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then60() {
	__ractx._raafe7ace6Step61()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If58() {
	if __ractx._raafe7ace6Cond59() {
		__ractx._raafe7ace6Then60()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond63() bool {
	return __ractx.v11.Kind != "SPAN_KIND_SERVER"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step65() {
	__ractx.v0.Errorf("model.chat kind = %q", __ractx.v11.Kind)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then64() {
	__ractx._raafe7ace6Step65()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If62() {
	if __ractx._raafe7ace6Cond63() {
		__ractx._raafe7ace6Then64()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond67() bool {
	return __ractx.v14 != __ractx.v1.URL()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit68() {
	__ractx.v14 = __ractx.v11.Attributes["gen_ai.provider.name"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step70() {
	__ractx.v0.Errorf("gen_ai.provider.name = %q, want %q", __ractx.v14, __ractx.v1.URL())
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then69() {
	__ractx._raafe7ace6Step70()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If66() {
	__ractx._raafe7ace6IfInit68()
	if __ractx._raafe7ace6Cond67() {
		__ractx._raafe7ace6Then69()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond72() bool {
	return __ractx.v15 != "fake-1"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit73() {
	__ractx.v15 = __ractx.v11.Attributes["gen_ai.request.model"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step75() {
	__ractx.v0.Errorf("gen_ai.request.model = %q, want fake-1", __ractx.v15)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then74() {
	__ractx._raafe7ace6Step75()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If71() {
	__ractx._raafe7ace6IfInit73()
	if __ractx._raafe7ace6Cond72() {
		__ractx._raafe7ace6Then74()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond77() bool {
	return __ractx.v16 != "false"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit78() {
	__ractx.v16 = __ractx.v11.Attributes["gen_ai.request.stream"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step80() {
	__ractx.v0.Errorf("gen_ai.request.stream = %q, want false", __ractx.v16)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then79() {
	__ractx._raafe7ace6Step80()
}
