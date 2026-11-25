package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func SessionID(ctx context.Context) (result1 string) {
	__ractx := &_ra29082be8Ctx{v0: ctx}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		_ra29082be8RecoverReturn(value)
	}()
	defer func() {
		_ra29082be8RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra29082be8Ctx struct {
	v0     context.Context
	t1     string
	v2     sdktrace.ReadOnlySpan
	v3     bool
	v4     attribute.KeyValue
	v5     string
	defers []func()
	t7     []attribute.KeyValue
}

func (__ractx *_ra29082be8Ctx) _ra29082be8Cond2() bool {
	return __ractx.v0 == nil
}
func (__ractx *_ra29082be8Ctx) _ra29082be8Then3() {
	{
		__ractx.t1 = ""
		panic(_ra29082be8Return)
	}
}
func (__ractx *_ra29082be8Ctx) _ra29082be8If1() {
	if __ractx._ra29082be8Cond2() {
		__ractx._ra29082be8Then3()
	}
}
func (__ractx *_ra29082be8Ctx) _ra29082be8Step4() {
	__ractx.v2, __ractx.v3 = trace.SpanFromContext(__ractx.v0).(sdktrace.ReadOnlySpan)
}
func (__ractx *_ra29082be8Ctx) _ra29082be8Cond6() bool {
	return !__ractx.v3
}
func (__ractx *_ra29082be8Ctx) _ra29082be8Then7() {
	{
		__ractx.t1 = ""
		panic(_ra29082be8Return)
	}
}
func (__ractx *_ra29082be8Ctx) _ra29082be8If5() {
	if __ractx._ra29082be8Cond6() {
		__ractx._ra29082be8Then7()
	}
}
func (__ractx *_ra29082be8Ctx) _ra29082be8RangeValue9() {
	__ractx.t7 = __ractx.v2.Attributes()
}
func (__ractx *_ra29082be8Ctx) _ra29082be8Cond12() bool {
	return __ractx.v4.Key == attribute.Key("session.id")
}
func (__ractx *_ra29082be8Ctx) _ra29082be8Cond15() bool {
	return __ractx.v5 != ""
}
func (__ractx *_ra29082be8Ctx) _ra29082be8IfInit16() {
	__ractx.v5 = attributeText(__ractx.v4.Value)
}
func (__ractx *_ra29082be8Ctx) _ra29082be8Then17() {
	{
		__ractx.t1 = __ractx.v5
		panic(_ra29082be8Return)
	}
}
func (__ractx *_ra29082be8Ctx) _ra29082be8If14() {
	__ractx._ra29082be8IfInit16()
	if __ractx._ra29082be8Cond15() {
		__ractx._ra29082be8Then17()
	}
}
func (__ractx *_ra29082be8Ctx) _ra29082be8Then13() {
	__ractx._ra29082be8If14()
}
func (__ractx *_ra29082be8Ctx) _ra29082be8If11() {
	if __ractx._ra29082be8Cond12() {
		__ractx._ra29082be8Then13()
	}
}
func (__ractx *_ra29082be8Ctx) _ra29082be8Loop10() {
	__ractx._ra29082be8If11()
}
