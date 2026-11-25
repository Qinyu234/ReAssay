package telemetry

import "encoding/json"

func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond125() bool {
	return __ractx.v31.Value.IntValue == nil || *__ractx.v31.Value.IntValue != "200"
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep127() {
	__ractx.v0.Fatalf("http.status_code should be intValue 200: %+v", __ractx.v31.Value)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen126() {
	__ractx._ra500ab9bdStep127()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf124() {
	if __ractx._ra500ab9bdCond125() {
		__ractx._ra500ab9bdThen126()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond129() bool {
	return __ractx.v33 != nil
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit130() {
	__ractx.v33 = json.Unmarshal([]byte(otlpAttributeText(__ractx.v0,
		__ractx.v24, "langfuse.observation.usage_details")), &__ractx.v32)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep132() {
	__ractx.v0.Fatalf("usage_details is not valid JSON: %v", __ractx.v33)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen131() {
	__ractx._ra500ab9bdStep132()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf128() {
	__ractx._ra500ab9bdIfInit130()
	if __ractx._ra500ab9bdCond129() {
		__ractx._ra500ab9bdThen131()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep133() {
	__ractx.v34 = map[string]int{"input": 10, "output": 5,
		"total": 15, "cache_read_input_tokens": 3, "cache_creation_input_tokens": 2}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdRangeValue135() {
	__ractx.t39 = __ractx.v34
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond138() bool {
	return __ractx.v32[__ractx.v35] != __ractx.v36
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep140() {
	__ractx.v0.Fatalf("usage_details[%s] = %d, want %d: %v",
		__ractx.v35, __ractx.v32[__ractx.v35], __ractx.v36, __ractx.v32)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen139() {
	__ractx._ra500ab9bdStep140()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIf137() {
	if __ractx._ra500ab9bdCond138() {
		__ractx._ra500ab9bdThen139()
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdLoop136() {
	__ractx._ra500ab9bdIf137()
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdRange134() {
	__ractx._ra500ab9bdRangeValue135()
	for __ractx.v35, __ractx.v36 = range __ractx.t39 {
		if _ra500ab9bdRunLoop(1, func() {
			__ractx._ra500ab9bdLoop136()
		}) {
			return
		}
	}
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdCond142() bool {
	return __ractx.v37
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdIfInit143() {
	_, __ractx.v37 = __ractx.v32["reasoning"]
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdStep145() {
	__ractx.v0.Fatalf("usage_details should not contain reasoning: %v", __ractx.v32)
}
func (__ractx *_ra500ab9bdCtx) _ra500ab9bdThen144() {
	__ractx._ra500ab9bdStep145()
}
