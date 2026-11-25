package telemetry

import (
	"sort"
	"strconv"
)

func (__ractx *_ra802d9361Ctx) _ra802d9361RangeValue13() {
	__ractx.t17 = __ractx.v3
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Step15() {
	__ractx.v8 = append(__ractx.v8, __ractx.v9)
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Loop14() {
	__ractx._ra802d9361Step15()
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Range12() {
	__ractx._ra802d9361RangeValue13()
	for __ractx.v9 = range __ractx.t17 {
		if _ra802d9361RunLoop(3, func() {
			__ractx._ra802d9361Loop14()
		}) {
			return
		}
	}
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Step16() {
	sort.Strings(__ractx.v8)
	__ractx.v10 = make([]otlpAttribute, 0, len(__ractx.v8))
}
func (__ractx *_ra802d9361Ctx) _ra802d9361RangeValue18() {
	__ractx.t18 = __ractx.v8
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Step20() {
	__ractx.v10 = append(__ractx.v10, otlpAttribute{Key: __ractx.v11, Value: __ractx.v3[__ractx.v11]})
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Loop19() {
	__ractx._ra802d9361Step20()
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Range17() {
	__ractx._ra802d9361RangeValue18()
	for _, __ractx.v11 = range __ractx.t18 {
		if _ra802d9361RunLoop(4, func() {
			__ractx._ra802d9361Loop19()
		}) {
			return
		}
	}
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Step21() {
	__ractx.v12 = otlpSpan{TraceID: __ractx.v2.TraceID().String(),
		SpanID: __ractx.v2.SpanID().String(), Name: __ractx.v0.Name(),
		Kind: spanKindText(__ractx.v0.SpanKind()),
		StartTimeUnixNano: strconv.FormatInt(__ractx.v0.StartTime().UnixNano(),
			10), EndTimeUnixNano: strconv.FormatInt(__ractx.v0.EndTime().UnixNano(),
			10), Attributes: __ractx.v10,
		Status: otlpStatus{Code: StatusCode(__ractx.v0.Status().Code)}, Events: otlpEvents(__ractx.v0.Events())}
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Cond23() bool {
	return __ractx.v13.IsValid()
}
func (__ractx *_ra802d9361Ctx) _ra802d9361IfInit24() {
	__ractx.v13 = __ractx.v0.Parent()
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Step26() {
	__ractx.v12.ParentSpanID = __ractx.v13.SpanID().String()
}
func (__ractx *_ra802d9361Ctx) _ra802d9361Then25() {
	__ractx._ra802d9361Step26()
}
func (__ractx *_ra802d9361Ctx) _ra802d9361If22() {
	__ractx._ra802d9361IfInit24()
	if __ractx._ra802d9361Cond23() {
		__ractx._ra802d9361Then25()
	}
}
func (__ractx *_ra802d9361Ctx) execute() {
	__ractx._ra802d9361Step1()
	__ractx._ra802d9361Range2()
	__ractx._ra802d9361Step6()
	__ractx._ra802d9361Range7()
	__ractx._ra802d9361Step11()
	__ractx._ra802d9361Range12()
	__ractx._ra802d9361Step16()
	__ractx._ra802d9361Range17()
	__ractx._ra802d9361Step21()
	__ractx._ra802d9361If22()
	{
		__ractx.t1 = __ractx.v12
		panic(_ra802d9361Return)
	}
}

var _ra802d9361Return = &struct{}{}
