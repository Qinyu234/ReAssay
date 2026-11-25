package executor

import (
	"context"
	"reassay/agent"
	"reassay/perm"
	"reassay/telemetry"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func (e *Executor) Execute(ctx context.Context,
	capability perm.Capability, sessionID string, call Call) (result1 Operation, result2 Result) {
	__ractx := &_rae0141989Ctx{v0: e, v1: ctx, v2: capability, v3: sessionID, v4: call}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		_rae0141989RecoverReturn(value)
	}()
	defer func() {
		_rae0141989RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae0141989Ctx struct {
	v0     *Executor
	v1     context.Context
	v2     perm.Capability
	v3     string
	v4     Call
	t5     Operation
	t6     Result
	v7     trace.Span
	v8     Operation
	v9     error
	v10    agent.Result
	defers []func()
}

func (__ractx *_rae0141989Ctx) _rae0141989Step1() {
	__ractx.v1, __ractx.v7 = telemetry.From(__ractx.v1).Start(__ractx.v1,
		"tool.execute", trace.SpanKindInternal, attribute.String("tool.name",
			__ractx.v4.Name), attribute.String("tool.call_id", __ractx.v4.ID),
		attribute.String("reassay.session_id", __ractx.v3), attribute.String("session.id", __ractx.v3))
}
func (__ractx *_rae0141989Ctx) _rae0141989Step2() {
	__ractx.v8, __ractx.v9 = __ractx.v0.plan(__ractx.v2, __ractx.v3, __ractx.v4)
	__ractx.v8.TraceID, __ractx.v8.SpanID = telemetry.TraceIDs(__ractx.v1)
}
func (__ractx *_rae0141989Ctx) _rae0141989Step3() {
	__ractx.v7.SetAttributes(attribute.Bool("reassay.denied",
		__ractx.v8.Denied), attribute.String("reassay.reversibility", __ractx.v8.Reversibility))
}
func (__ractx *_rae0141989Ctx) _rae0141989Cond5() bool {
	return __ractx.v9 != nil || __ractx.v8.Denied
}
func (__ractx *_rae0141989Ctx) _rae0141989Cond8() bool {
	return __ractx.v9 != nil
}
func (__ractx *_rae0141989Ctx) _rae0141989Step10() {
	__ractx.v7.RecordError(__ractx.v9)
}
func (__ractx *_rae0141989Ctx) _rae0141989Then9() {
	__ractx._rae0141989Step10()
}
func (__ractx *_rae0141989Ctx) _rae0141989If7() {
	if __ractx._rae0141989Cond8() {
		__ractx._rae0141989Then9()
	}
}
func (__ractx *_rae0141989Ctx) _rae0141989Step11() {
	__ractx.v7.SetStatus(codes.Error, __ractx.v8.Reason)
}
func (__ractx *_rae0141989Ctx) _rae0141989Then6() {
	__ractx._rae0141989If7()
	__ractx._rae0141989Step11()
	{
		__ractx.t5, __ractx.t6 = __ractx.v8, deniedResult(__ractx.v8)
		panic(_rae0141989Return)
	}
}
func (__ractx *_rae0141989Ctx) _rae0141989If4() {
	if __ractx._rae0141989Cond5() {
		__ractx._rae0141989Then6()
	}
}
func (__ractx *_rae0141989Ctx) _rae0141989Step12() {
	__ractx.v10 = __ractx.v0.run(__ractx.v1, __ractx.v4)
	__ractx.v7.SetAttributes(attribute.Int("reassay.exit_code", __ractx.v10.ExitCode))
}
func (__ractx *_rae0141989Ctx) _rae0141989Cond14() bool {
	return __ractx.v10.ExitCode != 0
}
