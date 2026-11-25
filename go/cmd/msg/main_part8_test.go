package main

import (
	"reassay/agent"
	"reassay/filesystem"
	"reassay/llm"
	"reassay/store"
	"reflect"
	"testing"
)

type _ra3415f256Ctx struct {
	v0     *testing.T
	v1     []llm.Message
	v2     map[string]agent.Result
	v3     []store.Event
	v4     []string
	v5     store.Event
	v6     string
	v7     []string
	v8     store.Event
	defers []func()
	t10    []store.Event
	t11    []store.Event
}

func (__ractx *_ra3415f256Ctx) _ra3415f256Step1() {
	__ractx.v1 = []llm.Message{{Role: "user", Text: "look"},
		{Role: "assistant", ToolCalls: []llm.ToolCall{{ID: "c1",
			Name: "read"}}}, {Role: "tool", ToolCallID: "c1", Text: "1\tfoo"}, {Role: "assistant", Text: "finished looking"}}
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Step2() {
	__ractx.v2 = map[string]agent.Result{"c1": {Reads: []filesystem.Read{{Path: "a.txt",
		Digest: "d", Lines: 1, Via: "read", Call: "c1"}, {Path: "a.txt", Digest: "d", Lines: 1, Via: "read"}}}}
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Step3() {
	__ractx.v3 = toEvents(__ractx.v1, &llm.Response{}, 0, "", __ractx.v2)
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Step4() {
	__ractx.v4 = make([]string, 0, len(__ractx.v3))
}
func (__ractx *_ra3415f256Ctx) _ra3415f256RangeValue6() {
	__ractx.t10 = __ractx.v3
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Step8() {
	__ractx.v6 = __ractx.v5.Type
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Cond10() bool {
	return __ractx.v5.Type == "message"
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Step12() {
	__ractx.v6 = __ractx.v5.Role
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Then11() {
	__ractx._ra3415f256Step12()
}
func (__ractx *_ra3415f256Ctx) _ra3415f256If9() {
	if __ractx._ra3415f256Cond10() {
		__ractx._ra3415f256Then11()
	}
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Step13() {
	__ractx.v4 = append(__ractx.v4, __ractx.v6)
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Loop7() {
	__ractx._ra3415f256Step8()
	__ractx._ra3415f256If9()
	__ractx._ra3415f256Step13()
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Range5() {
	__ractx._ra3415f256RangeValue6()
	for _, __ractx.v5 = range __ractx.t10 {
		if _ra3415f256RunLoop(1, func() {
			__ractx._ra3415f256Loop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Step14() {
	__ractx.v7 = []string{"user", "assistant", "read", "read", "tool", "assistant"}
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Cond16() bool {
	return !reflect.DeepEqual(__ractx.v4, __ractx.v7)
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Step18() {
	__ractx.v0.Fatalf("event order = %v, want %v", __ractx.v4, __ractx.v7)
}
func (__ractx *_ra3415f256Ctx) _ra3415f256Then17() {
	__ractx._ra3415f256Step18()
}
