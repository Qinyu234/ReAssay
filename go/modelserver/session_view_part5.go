package modelserver

import (
	"fmt"
	"reassay/store"
)

func _ra36ac8b35All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra36ac8b35Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func assistantEvent(requestID string, response ChatResponse) store.Event {
	calls := make([]store.ToolCall, 0, len(response.ToolCalls))
	for _, call := range response.ToolCalls {
		calls = append(calls, store.ToolCall{ID: call.ID, Name: call.Name, Arguments: call.Arguments})
	}
	return store.Event{ID: requestID, Type: "message", Dir: "in",
		Role: "assistant", Content: response.Text, ToolCalls: calls,
		Ms: response.Ms, TTFTMs: response.TTFTMs, Input: response.Usage.Input,
		Cached: response.Usage.CacheRead, CacheWrite: response.Usage.CacheWrite,
		Output: response.Usage.Output, Reasoning: response.Usage.Reasoning}
}
func appendAssistantOnce(st *store.Store, id, requestID string, response ChatResponse) (result1 error) {
	__ractx := &_ra90a0c32aCtx{v0: st, v1: id, v2: requestID, v3: response}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra90a0c32aRecoverReturn(value)
	}()
	defer func() {
		_ra90a0c32aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra90a0c32aCtx struct {
	v0     *store.Store
	v1     string
	v2     string
	v3     ChatResponse
	t4     error
	v5     *store.Session
	v6     error
	v7     store.Event
	v8     store.Event
	defers []func()
	t10    []store.Event
}

func (__ractx *_ra90a0c32aCtx) _ra90a0c32aStep1() {
	__ractx.v5, __ractx.v6 = __ractx.v0.Load(__ractx.v1)
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aCond3() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aThen4() {
	{
		__ractx.t4 = __ractx.v6
		panic(_ra90a0c32aReturn)
	}
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aIf2() {
	if __ractx._ra90a0c32aCond3() {
		__ractx._ra90a0c32aThen4()
	}
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aStep5() {
	__ractx.v7 = assistantEvent(__ractx.v2, __ractx.v3)
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aRangeValue7() {
	__ractx.t10 = __ractx.v5.Events
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aCond10() bool {
	return _raAll(func() bool {
		return __ractx.v8.ID == __ractx.v2
	}, func() bool {
		return __ractx.v8.Type == "message"
	}, func() bool {
		return __ractx.v8.Role == "assistant"
	})
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aCond13() bool {
	return !sameAssistant(__ractx.v8, __ractx.v7)
}
func (__ractx *_ra90a0c32aCtx) _ra90a0c32aThen14() {
	{
		__ractx.t4 = fmt.Errorf("assistant replay content differs for request %s", __ractx.v2)
		panic(_ra90a0c32aReturn)
	}
}
