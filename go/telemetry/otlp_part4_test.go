package telemetry

import (
	"strconv"
	"testing"
)

func otlpAttributeText(t *testing.T, span otlpTestSpan, key string) (result1 string) {
	__ractx := &_ra23afea1Ctx{v0: t, v1: span, v2: key}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_ra23afea1RecoverReturn(value)
	}()
	defer func() {
		_ra23afea1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra23afea1Ctx struct {
	v0     *testing.T
	v1     otlpTestSpan
	v2     string
	t3     string
	v4     otlpTestAttribute
	defers []func()
}

func (__ractx *_ra23afea1Ctx) _ra23afea1Step1() {
	__ractx.v0.Helper()
}
func (__ractx *_ra23afea1Ctx) _ra23afea1Step2() {
	__ractx.v4 = findOTLPAttribute(__ractx.v0, __ractx.v1, __ractx.v2)
}
func (__ractx *_ra23afea1Ctx) _ra23afea1Case4() bool {
	return __ractx.v4.Value.StringValue != nil
}
func (__ractx *_ra23afea1Ctx) _ra23afea1CaseBody5() {
	{
		__ractx.t3 = *__ractx.v4.Value.StringValue
		panic(_ra23afea1Return)
	}
}
func (__ractx *_ra23afea1Ctx) _ra23afea1Case6() bool {
	return __ractx.v4.Value.IntValue != nil
}
func (__ractx *_ra23afea1Ctx) _ra23afea1CaseBody7() {
	{
		__ractx.t3 = *__ractx.v4.Value.IntValue
		panic(_ra23afea1Return)
	}
}
func (__ractx *_ra23afea1Ctx) _ra23afea1Case8() bool {
	return __ractx.v4.Value.BoolValue != nil
}
func (__ractx *_ra23afea1Ctx) _ra23afea1CaseBody9() {
	{
		__ractx.t3 = strconv.FormatBool(*__ractx.v4.Value.BoolValue)
		panic(_ra23afea1Return)
	}
}
func (__ractx *_ra23afea1Ctx) _ra23afea1Case10() bool {
	return __ractx.v4.Value.DoubleValue != nil
}
func (__ractx *_ra23afea1Ctx) _ra23afea1CaseBody11() {
	{
		__ractx.t3 = strconv.FormatFloat(*__ractx.v4.Value.DoubleValue, 'g', -1, 64)
		panic(_ra23afea1Return)
	}
}
func (__ractx *_ra23afea1Ctx) _ra23afea1Step13() {
	__ractx.v0.Fatalf("attribute %q has no value", __ractx.v2)
}
func (__ractx *_ra23afea1Ctx) _ra23afea1SwitchDefault12() {
	__ractx._ra23afea1Step13()
	{
		__ractx.t3 = ""
		panic(_ra23afea1Return)
	}
}
func (__ractx *_ra23afea1Ctx) _ra23afea1Case14() {
	if __ractx._ra23afea1Case10() {
		__ractx._ra23afea1CaseBody11()
		return
	} else {
		__ractx._ra23afea1SwitchDefault12()
	}
}
func (__ractx *_ra23afea1Ctx) _ra23afea1Case15() {
	if __ractx._ra23afea1Case8() {
		__ractx._ra23afea1CaseBody9()
		return
	} else {
		__ractx._ra23afea1Case14()
	}
}
