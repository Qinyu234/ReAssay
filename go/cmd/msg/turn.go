package main

import (
	"reassay/llm"
	"reassay/store"
)

func buildRequest(opts msgOptions, text, system string, messages []store.Event) (result1 llm.Request) {
	__ractx := &_radab29ab2Ctx{v0: opts, v1: text, v2: system, v3: messages}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_radab29ab2RecoverReturn(value)
	}()
	defer func() {
		_radab29ab2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _radab29ab2Ctx struct {
	v0     msgOptions
	v1     string
	v2     string
	v3     []store.Event
	t4     llm.Request
	v5     llm.Request
	v6     store.Event
	v7     llm.Message
	v8     store.ToolCall
	defers []func()
	t10    []store.Event
	t11    []store.ToolCall
}

func (__ractx *_radab29ab2Ctx) _radab29ab2Step1() {
	__ractx.v5 = llm.Request{Provider: __ractx.v0.provider,
		Model: __ractx.v0.model, System: __ractx.v2, MaxTokens: __ractx.v0.maxTokens}
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Cond3() bool {
	return __ractx.v0.temperature >= 0
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Step5() {
	__ractx.v5.Temperature = &__ractx.v0.temperature
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Then4() {
	__ractx._radab29ab2Step5()
}
func (__ractx *_radab29ab2Ctx) _radab29ab2If2() {
	if __ractx._radab29ab2Cond3() {
		__ractx._radab29ab2Then4()
	}
}
func (__ractx *_radab29ab2Ctx) _radab29ab2RangeValue7() {
	__ractx.t10 = __ractx.v3
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Step9() {
	__ractx.v7 = llm.Message{Role: __ractx.v6.Role, Text: __ractx.v6.Content, ToolCallID: __ractx.v6.ToolCallID}
}
func (__ractx *_radab29ab2Ctx) _radab29ab2RangeValue11() {
	__ractx.t11 = __ractx.v6.ToolCalls
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Step13() {
	__ractx.v7.ToolCalls = append(__ractx.v7.ToolCalls,
		llm.ToolCall{ID: __ractx.v8.ID, Name: __ractx.v8.Name, Arguments: __ractx.v8.Arguments})
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Loop12() {
	__ractx._radab29ab2Step13()
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Range10() {
	__ractx._radab29ab2RangeValue11()
	for _, __ractx.v8 = range __ractx.t11 {
		if _radab29ab2RunLoop(2, func() {
			__ractx._radab29ab2Loop12()
		}) {
			return
		}
	}
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Step14() {
	__ractx.v5.Messages = append(__ractx.v5.Messages, __ractx.v7)
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Loop8() {
	__ractx._radab29ab2Step9()
	__ractx._radab29ab2Range10()
	__ractx._radab29ab2Step14()
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Range6() {
	__ractx._radab29ab2RangeValue7()
	for _, __ractx.v6 = range __ractx.t10 {
		if _radab29ab2RunLoop(1, func() {
			__ractx._radab29ab2Loop8()
		}) {
			return
		}
	}
}
