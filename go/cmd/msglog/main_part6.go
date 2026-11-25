package main

import (
	"fmt"
	"reassay/store"
	"time"
)

type _ra245246c7Ctx struct {
	v0     *store.Session
	v1     []store.Event
	v2     store.Summary
	v3     int
	v4     store.Event
	v5     string
	v6     string
	v7     bool
	v8     store.ToolCall
	v9     string
	v10    string
	defers []func()
	t12    []store.Event
	t13    []store.ToolCall
}

func (__ractx *_ra245246c7Ctx) _ra245246c7Step1() {
	__ractx.v1 = __ractx.v0.Events
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step2() {
	__ractx.v2 = store.Summarize(__ractx.v0)
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step3() {
	fmt.Printf("[%s] %s/%s\n", __ractx.v0.ID(), __ractx.v0.Header.Provider, __ractx.v0.Header.Model)
	fmt.Printf("project %s\n", __ractx.v0.Header.Cwd)
	fmt.Printf("%d turns | input %d uncached + %d cached | output %d | %s → %s\n\n",
		__ractx.v2.Turns, __ractx.v2.Input, __ractx.v2.Cached,
		__ractx.v2.Output, time.UnixMilli(__ractx.v0.Header.CreatedAt).Local().Format("01-02 15:04"),
		__ractx.v2.Last.Local().Format("15:04"))
}
func (__ractx *_ra245246c7Ctx) _ra245246c7RangeValue5() {
	__ractx.t12 = __ractx.v1
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step7() {
	__ractx.v5 = "→"
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Cond9() bool {
	return __ractx.v4.Dir == "in"
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step11() {
	__ractx.v5 = "←"
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Then10() {
	__ractx._ra245246c7Step11()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7If8() {
	if __ractx._ra245246c7Cond9() {
		__ractx._ra245246c7Then10()
	}
}
func (__ractx *_ra245246c7Ctx) _ra245246c7SwitchInit13() {
	__ractx.v6, __ractx.v7 = aside(__ractx.v4, __ractx.v5)
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Case14() bool {
	return __ractx.v7
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step16() {
	fmt.Print(__ractx.v6)
}
func (__ractx *_ra245246c7Ctx) _ra245246c7CaseBody15() {
	__ractx._ra245246c7Step16()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Case17() bool {
	return __ractx.v4.Role == "assistant" && len(__ractx.v4.ToolCalls) > 0
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Cond20() bool {
	return __ractx.v4.Content != ""
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step22() {
	fmt.Printf("%s assistant: %s\n", __ractx.v5, __ractx.v4.Content)
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Then21() {
	__ractx._ra245246c7Step22()
}
func (__ractx *_ra245246c7Ctx) _ra245246c7If19() {
	if __ractx._ra245246c7Cond20() {
		__ractx._ra245246c7Then21()
	}
}
func (__ractx *_ra245246c7Ctx) _ra245246c7RangeValue24() {
	__ractx.t13 = __ractx.v4.ToolCalls
}
func (__ractx *_ra245246c7Ctx) _ra245246c7Step26() {
	fmt.Printf("   ⟩ %s %s\n", __ractx.v8.Name, __ractx.v8.Arguments)
}
