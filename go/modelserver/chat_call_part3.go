package modelserver

import (
	"context"
	"reassay/llm"
)

type _raaefd69cCtx struct {
	v0     *Server
	v1     context.Context
	v2     ChatRequest
	v3     func(string)
	t4     *ChatResponse
	t5     []string
	t6     error
	v7     func()
	v8     error
	v9     *llm.Client
	v10    llm.Request
	v11    *ChatResponse
	v12    []string
	v13    UsageLine
	v14    UsageLine
	v15    error
	defers []func()
}

func (__ractx *_raaefd69cCtx) _raaefd69cStep1() {
	__ractx.v7, __ractx.v8 = __ractx.v0.takeSeat(__ractx.v1, __ractx.v2.Provider)
}
func (__ractx *_raaefd69cCtx) _raaefd69cCond3() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raaefd69cCtx) _raaefd69cThen4() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = nil, nil, __ractx.v8
		panic(_raaefd69cReturn)
	}
}
func (__ractx *_raaefd69cCtx) _raaefd69cIf2() {
	if __ractx._raaefd69cCond3() {
		__ractx._raaefd69cThen4()
	}
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep5() {
	__ractx.v9 = __ractx.v2.client
}
func (__ractx *_raaefd69cCtx) _raaefd69cCond7() bool {
	return __ractx.v9 == nil
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep9() {
	__ractx.v9 = __ractx.v0.client
}
func (__ractx *_raaefd69cCtx) _raaefd69cThen8() {
	__ractx._raaefd69cStep9()
}
func (__ractx *_raaefd69cCtx) _raaefd69cIf6() {
	if __ractx._raaefd69cCond7() {
		__ractx._raaefd69cThen8()
	}
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep10() {
	__ractx.v10 = llm.Request{Provider: __ractx.v2.Provider,
		Model: __ractx.v2.Model, System: __ractx.v2.System,
		Messages: toLLM(__ractx.v2.Messages), Tools: toLLMTools(__ractx.v2.Tools),
		MaxTokens: __ractx.v2.MaxTokens, Temperature: __ractx.v2.Temperature}
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep11() {
	__ractx.v11, __ractx.v12, __ractx.v8 = callLLM(__ractx.v1, __ractx.v9, __ractx.v10, __ractx.v2.Stream, __ractx.v3)
}
func (__ractx *_raaefd69cCtx) _raaefd69cCond13() bool {
	return __ractx.v8 != nil
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep15() {
	__ractx.v13 = __ractx.v0.usageLine(__ractx.v2, __ractx.v2.Model, 0)
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep16() {
	__ractx.v13.Error = __ractx.v8.Error()
}
func (__ractx *_raaefd69cCtx) _raaefd69cStep17() {
	_ = __ractx.v0.usage.append(__ractx.v13)
}
func (__ractx *_raaefd69cCtx) _raaefd69cThen14() {
	__ractx._raaefd69cStep15()
	__ractx._raaefd69cStep16()
	__ractx._raaefd69cStep17()
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = nil, __ractx.v12, chatFailure(__ractx.v8)
		panic(_raaefd69cReturn)
	}
}
func (__ractx *_raaefd69cCtx) _raaefd69cIf12() {
	if __ractx._raaefd69cCond13() {
		__ractx._raaefd69cThen14()
	}
}
