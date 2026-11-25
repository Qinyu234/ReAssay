package main

import (
	"reassay/agent"
	"reassay/filesystem"
	"reassay/llm"
	"reassay/store"
	"time"
)

func toEvents(msgs []llm.Message, final *llm.Response,
	elapsed time.Duration, parent string, fsResults map[string]agent.Result) (result1 []store.Event) {
	__ractx := &_ra85dc77daCtx{v0: msgs, v1: final, v2: elapsed, v3: parent, v4: fsResults}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		_ra85dc77daRecoverReturn(value)
	}()
	defer func() {
		_ra85dc77daRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra85dc77daCtx struct {
	v0     []llm.Message
	v1     *llm.Response
	v2     time.Duration
	v3     string
	v4     map[string]agent.Result
	t5     []store.Event
	v6     []store.Event
	v7     llm.Message
	v8     agent.Result
	v9     bool
	v10    store.Event
	v11    agent.Result
	v12    bool
	v13    filesystem.Atom
	v14    llm.ToolCall
	v15    int
	defers []func()
	t17    []llm.Message
	t18    []filesystem.Atom
	t19    []llm.ToolCall
}

func (__ractx *_ra85dc77daCtx) _ra85dc77daStep1() {
	__ractx.v6 = make([]store.Event, 0, len(__ractx.v0))
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daRangeValue3() {
	__ractx.t17 = __ractx.v0
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daCond6() bool {
	return __ractx.v7.Role == "tool"
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daCond9() bool {
	return __ractx.v9
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daIfInit10() {
	__ractx.v8, __ractx.v9 = __ractx.v4[__ractx.v7.ToolCallID]
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep12() {
	__ractx.v6 = appendToolSideEvents(__ractx.v6, __ractx.v7.ToolCallID, __ractx.v8, &__ractx.v3)
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daThen11() {
	__ractx._ra85dc77daStep12()
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daIf8() {
	__ractx._ra85dc77daIfInit10()
	if __ractx._ra85dc77daCond9() {
		__ractx._ra85dc77daThen11()
	}
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daThen7() {
	__ractx._ra85dc77daIf8()
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daIf5() {
	if __ractx._ra85dc77daCond6() {
		__ractx._ra85dc77daThen7()
	}
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep13() {
	__ractx.v10 = store.Event{Type: "message", Dir: direction(__ractx.v7.Role),
		ID: store.NewID(), Parent: __ractx.v3, Role: __ractx.v7.Role,
		Content: __ractx.v7.Text, ToolCallID: __ractx.v7.ToolCallID}
	__ractx.v3 = __ractx.v10.ID
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daCond15() bool {
	return __ractx.v12 && __ractx.v7.Role == "tool"
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daIfInit16() {
	__ractx.v11, __ractx.v12 = __ractx.v4[__ractx.v7.ToolCallID]
}
func (__ractx *_ra85dc77daCtx) _ra85dc77daStep18() {
	__ractx.v10.FsSeq = __ractx.v11.Seq
	__ractx.v10.FsChanged = __ractx.v11.Changed
}
