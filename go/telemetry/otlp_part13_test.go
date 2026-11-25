package telemetry

func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf141() {
	__ractx._ra500ab9bdIfInit143()
	if __ractx._ra500ab9bdCond142() {
		__ractx._ra500ab9bdThen144()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond147() bool {
	return __ractx.v24.Status.Code != "STATUS_CODE_OK"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep149() {
	__ractx.v0.Fatalf("model.chat status = %q, want STATUS_CODE_OK", __ractx.v24.Status.Code)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen148() {
	__ractx._ra500ab9bdStep149()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf146() {
	if __ractx._ra500ab9bdCond147() {
		__ractx._ra500ab9bdThen148()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond151() bool {
	return len(__ractx.v24.Events) != 1 || __ractx.v24.Events[0].Name != "cache.hit"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep153() {
	__ractx.v0.Fatalf("model.chat events = %+v", __ractx.v24.Events)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen152() {
	__ractx._ra500ab9bdStep153()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf150() {
	if __ractx._ra500ab9bdCond151() {
		__ractx._ra500ab9bdThen152()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond155() bool {
	return __ractx.v24.StartTimeUnixNano == "" || __ractx.v24.EndTimeUnixNano == ""
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep157() {
	__ractx.v0.Fatalf("time fields are empty: %+v", __ractx.v24)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen156() {
	__ractx._ra500ab9bdStep157()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf154() {
	if __ractx._ra500ab9bdCond155() {
		__ractx._ra500ab9bdThen156()
	}
}
