package telemetry

import (
	"context"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func (e *spanExporter) ExportSpans(_ context.Context, spans []sdktrace.ReadOnlySpan) (result1 error) {
	__ractx := &_rae49a3462Ctx{v0: e, v1: spans}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		_rae49a3462RecoverReturn(value)
	}()
	defer func() {
		_rae49a3462RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae49a3462Ctx struct {
	v0     *spanExporter
	v1     []sdktrace.ReadOnlySpan
	t2     error
	v3     sdktrace.ReadOnlySpan
	v4     []byte
	v5     error
	v6     error
	defers []func()
	t8     []sdktrace.ReadOnlySpan
}

func (__ractx *_rae49a3462Ctx) _rae49a3462RangeValue2() {
	__ractx.t8 = __ractx.v1
}
func (__ractx *_rae49a3462Ctx) _rae49a3462Step4() {
	__ractx.v4, __ractx.v5 = encodeSpan(__ractx.v3)
}
func (__ractx *_rae49a3462Ctx) _rae49a3462Cond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_rae49a3462Ctx) _rae49a3462Then7() {
	{
		__ractx.t2 = __ractx.v5
		panic(_rae49a3462Return)
	}
}
func (__ractx *_rae49a3462Ctx) _rae49a3462If5() {
	if __ractx._rae49a3462Cond6() {
		__ractx._rae49a3462Then7()
	}
}
func (__ractx *_rae49a3462Ctx) _rae49a3462Cond9() bool {
	return __ractx.v6 != nil
}
func (__ractx *_rae49a3462Ctx) _rae49a3462IfInit10() {
	__ractx.v6 = __ractx.v0.recorder.writeLine(__ractx.v4)
}
func (__ractx *_rae49a3462Ctx) _rae49a3462Then11() {
	{
		__ractx.t2 = __ractx.v6
		panic(_rae49a3462Return)
	}
}
func (__ractx *_rae49a3462Ctx) _rae49a3462If8() {
	__ractx._rae49a3462IfInit10()
	if __ractx._rae49a3462Cond9() {
		__ractx._rae49a3462Then11()
	}
}
func (__ractx *_rae49a3462Ctx) _rae49a3462Loop3() {
	__ractx._rae49a3462Step4()
	__ractx._rae49a3462If5()
	__ractx._rae49a3462If8()
}
func (__ractx *_rae49a3462Ctx) _rae49a3462Range1() {
	__ractx._rae49a3462RangeValue2()
	for _, __ractx.v3 = range __ractx.t8 {
		if _rae49a3462RunLoop(1, func() {
			__ractx._rae49a3462Loop3()
		}) {
			return
		}
	}
}
func (__ractx *_rae49a3462Ctx) execute() {
	__ractx._rae49a3462Range1()
	{
		__ractx.t2 = nil
		panic(_rae49a3462Return)
	}
}

var _rae49a3462Return = &struct{}{}

type _rae49a3462Loop struct {
	id        int
	breakLoop bool
}
