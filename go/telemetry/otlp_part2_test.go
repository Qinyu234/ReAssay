package telemetry

import "testing"

func otlpTestSpans(t *testing.T, payload otlpTestPayload) (result1 map[string]otlpTestSpan) {
	__ractx := &_ra78b20196Ctx{v0: t, v1: payload}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_ra78b20196RecoverReturn(value)
	}()
	defer func() {
		_ra78b20196RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra78b20196Ctx struct {
	v0     *testing.T
	v1     otlpTestPayload
	t2     map[string]otlpTestSpan
	v3     otlpTestResourceSpans
	v4     map[string]otlpTestSpan
	v5     otlpTestSpan
	defers []func()
	t7     []otlpTestSpan
}

func (__ractx *_ra78b20196Ctx) _ra78b20196Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Cond3() bool {
	return len(__ractx.v1.ResourceSpans) != 1
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Step5() {
	__ractx.v0.Fatalf("resourceSpans count = %d, want 1", len(__ractx.v1.ResourceSpans))
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Then4() {
	__ractx._ra78b20196Step5()
}
func (__ractx *_ra78b20196Ctx) _ra78b20196If2() {
	if __ractx._ra78b20196Cond3() {
		__ractx._ra78b20196Then4()
	}
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Step6() {
	__ractx.v3 = __ractx.v1.ResourceSpans[0]
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Cond8() bool {
	return len(__ractx.v3.ScopeSpans) != 1
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Step10() {
	__ractx.v0.Fatalf("scopeSpans count = %d, want 1", len(__ractx.v3.ScopeSpans))
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Then9() {
	__ractx._ra78b20196Step10()
}
func (__ractx *_ra78b20196Ctx) _ra78b20196If7() {
	if __ractx._ra78b20196Cond8() {
		__ractx._ra78b20196Then9()
	}
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Cond12() bool {
	return __ractx.v3.ScopeSpans[0].Scope.Name != tracerName
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Step14() {
	__ractx.v0.Fatalf("scope.name = %q, want %q", __ractx.v3.ScopeSpans[0].Scope.Name, tracerName)
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Then13() {
	__ractx._ra78b20196Step14()
}
func (__ractx *_ra78b20196Ctx) _ra78b20196If11() {
	if __ractx._ra78b20196Cond12() {
		__ractx._ra78b20196Then13()
	}
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Step15() {
	__ractx.v4 = make(map[string]otlpTestSpan, len(__ractx.v3.ScopeSpans[0].Spans))
}
func (__ractx *_ra78b20196Ctx) _ra78b20196RangeValue17() {
	__ractx.t7 = __ractx.v3.ScopeSpans[0].Spans
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Step19() {
	__ractx.v4[__ractx.v5.Name] = __ractx.v5
}
func (__ractx *_ra78b20196Ctx) _ra78b20196Loop18() {
	__ractx._ra78b20196Step19()
}
