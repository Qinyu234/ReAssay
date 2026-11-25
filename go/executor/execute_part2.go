package executor

import (
	"context"
	"reassay/agent"
	"reassay/llm"

	"go.opentelemetry.io/otel/codes"
)

func (__ractx *_rae0141989Ctx) _rae0141989Step16() {
	__ractx.v7.SetStatus(codes.Error, "tool failed")
}
func (__ractx *_rae0141989Ctx) _rae0141989Then15() {
	__ractx._rae0141989Step16()
}
func (__ractx *_rae0141989Ctx) _rae0141989If13() {
	if __ractx._rae0141989Cond14() {
		__ractx._rae0141989Then15()
	}
}
func (__ractx *_rae0141989Ctx) execute() {
	__ractx._rae0141989Step1()
	{
		deferFn := __ractx.v7.End
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
	__ractx._rae0141989Step2()
	__ractx._rae0141989Step3()
	__ractx._rae0141989If4()
	__ractx._rae0141989Step12()
	__ractx._rae0141989If13()
	{
		__ractx.t5, __ractx.t6 = __ractx.v8, __ractx.v10
		panic(_rae0141989Return)
	}
}

var _rae0141989Return = &struct{}{}

type _rae0141989Loop struct {
	id        int
	breakLoop bool
}

func _rae0141989RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rae0141989RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rae0141989Return {
		panic(value)
	}
}
func _rae0141989RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rae0141989RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rae0141989RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rae0141989Loop)
	if !_rae0141989LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rae0141989LoopMatches(signal _rae0141989Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rae0141989All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rae0141989Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (e *Executor) run(ctx context.Context, call Call) agent.Result {
	if e.fs == nil {
		return agent.Result{Output: "executor has no filesystem", ExitCode: -1}
	}
	return agent.Execute(ctx, agent.FS{Manager: e.fs},
		agent.Files{Manager: e.fs}, llm.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
}
