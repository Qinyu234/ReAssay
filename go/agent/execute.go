package agent

import (
	"context"
	"reassay/llm"
	"time"
)

func Execute(ctx context.Context, exec Executor, tools Toolbox, call llm.ToolCall) (result1 Result) {
	__ractx := &_ra5765f026Ctx{v0: ctx, v1: exec, v2: tools, v3: call}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra5765f026RecoverReturn(value)
	}()
	defer func() {
		_ra5765f026RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5765f026Ctx struct {
	v0     context.Context
	v1     Executor
	v2     Toolbox
	v3     llm.ToolCall
	t4     Result
	v5     time.Time
	v6     Result
	v7     string
	v8     error
	defers []func()
	t10    string
}

func (__ractx *_ra5765f026Ctx) _ra5765f026Step1() {
	__ractx.v5 = time.Now()
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Case3() bool {
	return __ractx.t10 == "bash"
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Step5() {
	__ractx.v7, __ractx.v8 = parseCommand(__ractx.v3.Arguments)
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Case7() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Step9() {
	__ractx.v6 = badArguments(__ractx.v3, __ractx.v8)
}
func (__ractx *_ra5765f026Ctx) _ra5765f026CaseBody8() {
	__ractx._ra5765f026Step9()
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Case10() bool {
	return __ractx.v1 == nil
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Step12() {
	__ractx.v6 = Result{Output: "no executor: bash cannot be dispatched", ExitCode: -1}
}
func (__ractx *_ra5765f026Ctx) _ra5765f026CaseBody11() {
	__ractx._ra5765f026Step12()
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Step14() {
	__ractx.v6 = __ractx.v1.Run(__ractx.v0, __ractx.v7, __ractx.v3.ID)
}
func (__ractx *_ra5765f026Ctx) _ra5765f026SwitchDefault13() {
	__ractx._ra5765f026Step14()
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Case15() {
	if __ractx._ra5765f026Case10() {
		__ractx._ra5765f026CaseBody11()
		return
	} else {
		__ractx._ra5765f026SwitchDefault13()
	}
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Case16() {
	if __ractx._ra5765f026Case7() {
		__ractx._ra5765f026CaseBody8()
		return
	} else {
		__ractx._ra5765f026Case15()
	}
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Switch6() {
	__ractx._ra5765f026Case16()
}
func (__ractx *_ra5765f026Ctx) _ra5765f026CaseBody4() {
	__ractx._ra5765f026Step5()
	__ractx._ra5765f026Switch6()
}
func (__ractx *_ra5765f026Ctx) _ra5765f026Step18() {
	__ractx.v6 = executeTool(__ractx.v0, __ractx.v2, __ractx.v3)
}
func (__ractx *_ra5765f026Ctx) _ra5765f026SwitchDefault17() {
	__ractx._ra5765f026Step18()
}
