package telemetry

import (
	"strconv"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func otlpEvents(events []sdktrace.Event) []otlpEvent {
	if len(events) == 0 {
		return nil
	}
	out := make([]otlpEvent, 0, len(events))
	for _, event := range events {
		out = append(out, otlpEvent{Name: event.Name, TimeUnixNano: strconv.FormatInt(event.Time.UnixNano(), 10)})
	}
	return out
}
func otlpValueFromAttribute(value attribute.Value) (result1 otlpValue) {
	__ractx := &_ra30ecd8b5Ctx{v0: value}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra30ecd8b5RecoverReturn(value)
	}()
	defer func() {
		_ra30ecd8b5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra30ecd8b5Ctx struct {
	v0     attribute.Value
	t1     otlpValue
	v2     bool
	v3     string
	v4     float64
	v5     string
	v6     string
	defers []func()
	t8     attribute.Type
}

func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Case2() bool {
	return __ractx.t8 == attribute.BOOL
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Step4() {
	__ractx.v2 = __ractx.v0.AsBool()
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5CaseBody3() {
	__ractx._ra30ecd8b5Step4()
	{
		__ractx.t1 = otlpValue{BoolValue: &__ractx.v2}
		panic(_ra30ecd8b5Return)
	}
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Case5() bool {
	return __ractx.t8 == attribute.INT64
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Step7() {
	__ractx.v3 = strconv.FormatInt(__ractx.v0.AsInt64(), 10)
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5CaseBody6() {
	__ractx._ra30ecd8b5Step7()
	{
		__ractx.t1 = otlpValue{IntValue: &__ractx.v3}
		panic(_ra30ecd8b5Return)
	}
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Case8() bool {
	return __ractx.t8 == attribute.FLOAT64
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Step10() {
	__ractx.v4 = __ractx.v0.AsFloat64()
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5CaseBody9() {
	__ractx._ra30ecd8b5Step10()
	{
		__ractx.t1 = otlpValue{DoubleValue: &__ractx.v4}
		panic(_ra30ecd8b5Return)
	}
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Case11() bool {
	return __ractx.t8 == attribute.STRINGSLICE
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5Step13() {
	__ractx.v5 = strings.Join(__ractx.v0.AsStringSlice(), ",")
}
func (__ractx *_ra30ecd8b5Ctx) _ra30ecd8b5CaseBody12() {
	__ractx._ra30ecd8b5Step13()
	{
		__ractx.t1 = otlpValue{StringValue: &__ractx.v5}
		panic(_ra30ecd8b5Return)
	}
}
