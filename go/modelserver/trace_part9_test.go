package modelserver_test

import "strings"

func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond102() bool {
	return __ractx.v21 != "fake-1"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit103() {
	__ractx.v21 = __ractx.v11.Attributes["gen_ai.response.model"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step105() {
	__ractx.v0.Errorf("gen_ai.response.model = %q, want fake-1", __ractx.v21)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then104() {
	__ractx._raafe7ace6Step105()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If101() {
	__ractx._raafe7ace6IfInit103()
	if __ractx._raafe7ace6Cond102() {
		__ractx._raafe7ace6Then104()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond107() bool {
	return __ractx.v22 != "10"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit108() {
	__ractx.v22 = __ractx.v11.Attributes["gen_ai.usage.input_tokens"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step110() {
	__ractx.v0.Errorf("gen_ai.usage.input_tokens = %q, want 10", __ractx.v22)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then109() {
	__ractx._raafe7ace6Step110()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If106() {
	__ractx._raafe7ace6IfInit108()
	if __ractx._raafe7ace6Cond107() {
		__ractx._raafe7ace6Then109()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond112() bool {
	return __ractx.v23 != "5"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit113() {
	__ractx.v23 = __ractx.v11.Attributes["gen_ai.usage.output_tokens"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step115() {
	__ractx.v0.Errorf("gen_ai.usage.output_tokens = %q, want 5", __ractx.v23)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then114() {
	__ractx._raafe7ace6Step115()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If111() {
	__ractx._raafe7ace6IfInit113()
	if __ractx._raafe7ace6Cond112() {
		__ractx._raafe7ace6Then114()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Cond117() bool {
	return __ractx.v24 != "2"
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6IfInit118() {
	__ractx.v24 = __ractx.v11.Attributes["gen_ai.usage.reasoning.output_tokens"]
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step120() {
	__ractx.v0.Errorf("gen_ai.usage.reasoning.output_tokens = %q, want 2", __ractx.v24)
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Then119() {
	__ractx._raafe7ace6Step120()
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6If116() {
	__ractx._raafe7ace6IfInit118()
	if __ractx._raafe7ace6Cond117() {
		__ractx._raafe7ace6Then119()
	}
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step121() {
	__ractx.v25 = __ractx.v1.last().traceparent
}
func (__ractx *_raafe7ace6Ctx) _raafe7ace6Step122() {
	__ractx.v26 = strings.Split(__ractx.v25, "-")
}
