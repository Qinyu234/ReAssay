package telemetry

import (
	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func buildOTLPPayload(spans []sdktrace.ReadOnlySpan) otlpPayload {
	converted := make([]otlpSpan, 0, len(spans))
	for _, span := range spans {
		converted = append(converted, buildOTLPSpan(span))
	}
	return otlpPayload{ResourceSpans: []otlpResourceSpans{{
		Resource: otlpResource{Attributes: []otlpAttribute{{Key: "service.name",
			Value: stringValue("reassay")}}},
		ScopeSpans: []otlpScopeSpans{{Scope: otlpScope{Name: tracerName}, Spans: converted}}}}}
}
func buildOTLPSpan(span sdktrace.ReadOnlySpan) (result1 otlpSpan) {
	__ractx := &_ra802d9361Ctx{v0: span}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra802d9361RecoverReturn(value)
	}()
	defer func() {
		_ra802d9361RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra802d9361Ctx struct {
	v0     sdktrace.ReadOnlySpan
	t1     otlpSpan
	v2     trace.SpanContext
	v3     map[string]otlpValue
	v4     attribute.KeyValue
	v5     map[string]string
	v6     string
	v7     string
	v8     []string
	v9     string
	v10    []otlpAttribute
	v11    string
	v12    otlpSpan
	v13    trace.SpanContext
	defers []func()
	t15    []attribute.KeyValue
	t16    map[string]string
	t17    map[string]otlpValue
	t18    []string
}

func (__ractx *_ra802d9361Ctx) _ra802d9361Step1() {
	__ractx.v2 = __ractx.v0.SpanContext()
	__ractx.v3 = make(map[string]otlpValue, len(__ractx.v0.Attributes())+8)
}
func (__ractx *_ra802d9361Ctx) _ra802d9361RangeValue3() {
	__ractx.t15 = __ractx.v0.Attributes()
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Step5() {
	__ractx.v3[string(__ractx.v4.Key)] = otlpValueFromAttribute(__ractx.v4.Value)
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Loop4() {
	__ractx._ra802d9361Step5()
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Range2() {
	__ractx._ra802d9361RangeValue3()
	for _, __ractx.v4 = range __ractx.t15 {
		if _ra802d9361RunLoop(1, func() {
			__ractx._ra802d9361Loop4()
		}) {
			return
		}
	}
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Step6() {
	__ractx.v5 = attributeMap(__ractx.v0.Attributes())
}
func (__ractx *_ra802d9361Ctx) _ra802d9361RangeValue8() {
	__ractx.t16 = langfuseAttributes(__ractx.v0.Name(), __ractx.v5)
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Step10() {
	__ractx.v3[__ractx.v6] = stringValue(__ractx.v7)
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Loop9() {
	__ractx._ra802d9361Step10()
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Range7() {
	__ractx._ra802d9361RangeValue8()
	for __ractx.v6, __ractx.v7 = range __ractx.t16 {
		if _ra802d9361RunLoop(2, func() {
			__ractx._ra802d9361Loop9()
		}) {
			return
		}
	}
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Step11() {
	__ractx.v8 = make([]string, 0, len(__ractx.v3))
}
