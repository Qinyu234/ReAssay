package main

import (
	"context"
	"fmt"
	"reassay/agent"
	"reassay/filesystem"
	"reassay/llm"
	"time"
)

type callModelArgs struct {
	ctx     context.Context
	opts    msgOptions
	req     llm.Request
	client  *llm.Client
	manager *filesystem.Manager
	start   time.Time
}

func callModel(args callModelArgs) (result1 *llm.Response, result2 []llm.Message,
	result3 map[string]agent.Result, result4 time.Duration, result5 error) {
	__ractx := &_raecdeaefbCtx{v0: args.ctx, v1: args.opts,
		v2: args.req, v3: args.client, v4: args.manager, v5: args.start}
	defer func() {
		value := recover()
		result1 = __ractx.t6
		result2 = __ractx.t7
		result3 = __ractx.t8
		result4 = __ractx.t9
		result5 = __ractx.t10
		_raecdeaefbRecoverReturn(value)
	}()
	defer func() {
		_raecdeaefbRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raecdeaefbCtx struct {
	v0     context.Context
	v1     msgOptions
	v2     llm.Request
	v3     *llm.Client
	v4     *filesystem.Manager
	v5     time.Time
	t6     *llm.Response
	t7     []llm.Message
	t8     map[string]agent.Result
	t9     time.Duration
	t10    error
	v11    map[string]agent.Result
	v12    *agent.Runner
	v13    *llm.Response
	v14    error
	v15    *llm.Response
	v16    error
	v17    *llm.Response
	v18    error
	defers []func()
}

func (__ractx *_raecdeaefbCtx) _raecdeaefbCond2() bool {
	return __ractx.v1.tools
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbStep4() {
	__ractx.v11 = make(map[string]agent.Result)
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbStep5() {
	__ractx.v12 = &agent.Runner{Client: __ractx.v3,
		Exec: agent.FS{Manager: __ractx.v4}, Tools: agent.Files{Manager: __ractx.v4}, OnText: func(d string) {
			fmt.Print(d)
		}, OnTool: printToolCall(__ractx.v11)}
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbStep6() {
	__ractx.v13, __ractx.v14 = __ractx.v12.Run(__ractx.v0, __ractx.v2)
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbCond8() bool {
	return __ractx.v14 == nil
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbStep10() {
	fmt.Println()
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbThen9() {
	__ractx._raecdeaefbStep10()
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbIf7() {
	if __ractx._raecdeaefbCond8() {
		__ractx._raecdeaefbThen9()
	}
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbThen3() {
	__ractx._raecdeaefbStep4()
	__ractx._raecdeaefbStep5()
	__ractx._raecdeaefbStep6()
	__ractx._raecdeaefbIf7()
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9,
			__ractx.t10 = __ractx.v13, __ractx.v12.Transcript, __ractx.v11, time.Since(__ractx.v5), __ractx.v14
		panic(_raecdeaefbReturn)
	}
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbIf1() {
	if __ractx._raecdeaefbCond2() {
		__ractx._raecdeaefbThen3()
	}
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbCond12() bool {
	return __ractx.v1.stream
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbStep14() {
	__ractx.v15, __ractx.v16 = llm.Stream(__ractx.v0, __ractx.v3, __ractx.v2, func(d string) {
		fmt.Print(d)
	})
}
