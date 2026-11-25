package telemetry

import (
	"encoding/json"
	"fmt"
	"strconv"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func encodeSpan(span sdktrace.ReadOnlySpan) ([]byte, error) {
	sc := span.SpanContext()
	record := spanRecord{TraceID: sc.TraceID().String(),
		SpanID: sc.SpanID().String(), Name: span.Name(),
		Kind: spanKindText(span.SpanKind()),
		StartTimeUnixNano: strconv.FormatInt(span.StartTime().UnixNano(),
			10), EndTimeUnixNano: strconv.FormatInt(span.EndTime().UnixNano(),
			10), Attributes: attributeMap(span.Attributes()),
		Status: spanStatus{Code: StatusCode(span.Status().Code)}, Events: eventRecords(span.Events())}
	if parent := span.Parent(); parent.IsValid() {
		record.ParentSpanID = parent.SpanID().String()
	}
	line, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("telemetry: encode trace: %w", err)
	}
	return append(line, '\n'), nil
}
func attributeMap(attrs []attribute.KeyValue) map[string]string {
	if len(attrs) == 0 {
		return nil
	}
	out := make(map[string]string, len(attrs))
	for _, attr := range attrs {
		out[string(attr.Key)] = attributeText(attr.Value)
	}
	return out
}
func attributeText(value attribute.Value) (result1 string) {
	__ractx := &_ra8ca89f76Ctx{v0: value}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra8ca89f76RecoverReturn(value)
	}()
	defer func() {
		_ra8ca89f76RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8ca89f76Ctx struct {
	v0     attribute.Value
	t1     string
	defers []func()
	t3     attribute.Type
}

func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Case2() bool {
	return __ractx.t3 == attribute.STRING
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76CaseBody3() {
	{
		__ractx.t1 = __ractx.v0.AsString()
		panic(_ra8ca89f76Return)
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Case4() bool {
	return __ractx.t3 == attribute.INT64
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76CaseBody5() {
	{
		__ractx.t1 = strconv.FormatInt(__ractx.v0.AsInt64(), 10)
		panic(_ra8ca89f76Return)
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Case6() bool {
	return __ractx.t3 == attribute.FLOAT64
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76CaseBody7() {
	{
		__ractx.t1 = strconv.FormatFloat(__ractx.v0.AsFloat64(), 'g', -1, 64)
		panic(_ra8ca89f76Return)
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Case8() bool {
	return __ractx.t3 == attribute.BOOL
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76CaseBody9() {
	{
		__ractx.t1 = strconv.FormatBool(__ractx.v0.AsBool())
		panic(_ra8ca89f76Return)
	}
}
func (__ractx *_ra8ca89f76Ctx) _ra8ca89f76Case10() bool {
	return __ractx.t3 == attribute.STRINGSLICE
}
