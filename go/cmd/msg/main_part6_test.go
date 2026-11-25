package main

import (
	"reassay/agent"
	"reassay/llm"
	"reassay/store"
	"reflect"
	"testing"
)

func TestToEventsPlacesTodoInsideTheTurn(t *testing.T) {
	__ractx := &_ra673af74aCtx{v0: t}
	defer func() {
		value := recover()
		_ra673af74aRecoverReturn(value)
	}()
	defer func() {
		_ra673af74aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra673af74aCtx struct {
	v0     *testing.T
	v1     []llm.Message
	v2     map[string]agent.Result
	v3     []store.Event
	v4     []string
	v5     store.Event
	v6     string
	v7     []string
	defers []func()
	t9     []store.Event
}

func (__ractx *_ra673af74aCtx) _ra673af74aStep1() {
	__ractx.v1 = []llm.Message{{Role: "user", Text: "do work"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "c1",
			Name: "todo"}}}, {Role: "tool", ToolCallID: "c1", Text: "☐ write file"}, {Role: "assistant", Text: "done"}}
}
func (__ractx *_ra673af74aCtx) _ra673af74aStep2() {
	__ractx.v2 = map[string]agent.Result{"c1": {Todo: []agent.TodoItem{{Content: "write file", Status: "pending"}}}}
}
func (__ractx *_ra673af74aCtx) _ra673af74aStep3() {
	__ractx.v3 = toEvents(__ractx.v1, &llm.Response{}, 0, "", __ractx.v2)
}
func (__ractx *_ra673af74aCtx) _ra673af74aStep4() {
	__ractx.v4 = make([]string, 0, len(__ractx.v3))
}
func (__ractx *_ra673af74aCtx) _ra673af74aRangeValue6() {
	__ractx.t9 = __ractx.v3
}
func (__ractx *_ra673af74aCtx) _ra673af74aStep8() {
	__ractx.v6 = __ractx.v5.Type
}
func (__ractx *_ra673af74aCtx) _ra673af74aCond10() bool {
	return __ractx.v5.Type == "message"
}
func (__ractx *_ra673af74aCtx) _ra673af74aStep12() {
	__ractx.v6 = __ractx.v5.Role
}
func (__ractx *_ra673af74aCtx) _ra673af74aThen11() {
	__ractx._ra673af74aStep12()
}
func (__ractx *_ra673af74aCtx) _ra673af74aIf9() {
	if __ractx._ra673af74aCond10() {
		__ractx._ra673af74aThen11()
	}
}
func (__ractx *_ra673af74aCtx) _ra673af74aStep13() {
	__ractx.v4 = append(__ractx.v4, __ractx.v6)
}
func (__ractx *_ra673af74aCtx) _ra673af74aLoop7() {
	__ractx._ra673af74aStep8()
	__ractx._ra673af74aIf9()
	__ractx._ra673af74aStep13()
}
func (__ractx *_ra673af74aCtx) _ra673af74aRange5() {
	__ractx._ra673af74aRangeValue6()
	for _, __ractx.v5 = range __ractx.t9 {
		if _ra673af74aRunLoop(1, func() {
			__ractx._ra673af74aLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra673af74aCtx) _ra673af74aStep14() {
	__ractx.v7 = []string{"user", "assistant", "todo", "tool", "assistant"}
}
func (__ractx *_ra673af74aCtx) _ra673af74aCond16() bool {
	return !reflect.DeepEqual(__ractx.v4, __ractx.v7)
}
func (__ractx *_ra673af74aCtx) _ra673af74aStep18() {
	__ractx.v0.Fatalf("event order = %v, want %v", __ractx.v4, __ractx.v7)
}
