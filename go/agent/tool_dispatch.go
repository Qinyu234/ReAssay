package agent

import (
	"context"
	"fmt"
	"reassay/llm"
)

func executeTool(ctx context.Context, tools Toolbox, call llm.ToolCall) (result1 Result) {
	__ractx := &_raaa421d51Ctx{v0: ctx, v1: tools, v2: call}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		_raaa421d51RecoverReturn(value)
	}()
	defer func() {
		_raaa421d51RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raaa421d51Ctx struct {
	v0     context.Context
	v1     Toolbox
	v2     llm.ToolCall
	t3     Result
	v4     string
	v5     int
	v6     int
	v7     error
	v8     string
	v9     string
	v10    error
	v11    string
	v12    string
	v13    string
	v14    error
	v15    []TodoItem
	v16    error
	defers []func()
	t18    string
}

func (__ractx *_raaa421d51Ctx) _raaa421d51Cond2() bool {
	return __ractx.v1 == nil
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Then3() {
	{
		__ractx.t3 = Result{Output: fmt.Sprintf("unknown tool: %s", __ractx.v2.Name), ExitCode: -1}
		panic(_raaa421d51Return)
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51If1() {
	if __ractx._raaa421d51Cond2() {
		__ractx._raaa421d51Then3()
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Case5() bool {
	return __ractx.t18 == "read"
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Step7() {
	__ractx.v4, __ractx.v5, __ractx.v6, __ractx.v7 = parseRead(__ractx.v2.Arguments)
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Cond9() bool {
	return __ractx.v7 != nil
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Then10() {
	{
		__ractx.t3 = badArguments(__ractx.v2, __ractx.v7)
		panic(_raaa421d51Return)
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51If8() {
	if __ractx._raaa421d51Cond9() {
		__ractx._raaa421d51Then10()
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51CaseBody6() {
	__ractx._raaa421d51Step7()
	__ractx._raaa421d51If8()
	{
		__ractx.t3 = __ractx.v1.Read(__ractx.v0, __ractx.v4, __ractx.v5, __ractx.v6)
		panic(_raaa421d51Return)
	}
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Case11() bool {
	return __ractx.t18 == "write"
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Step13() {
	__ractx.v8, __ractx.v9, __ractx.v10 = parseWrite(__ractx.v2.Arguments)
}
func (__ractx *_raaa421d51Ctx) _raaa421d51Cond15() bool {
	return __ractx.v10 != nil
}
