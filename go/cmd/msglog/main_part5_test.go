package main

import (
	"reassay/store"
	"testing"
)

func TestSummarizeIgnoresAsides(t *testing.T) {
	__ractx := &_ra3090b27eCtx{v0: t}
	defer func() {
		value := recover()
		_ra3090b27eRecoverReturn(value)
	}()
	defer func() {
		_ra3090b27eRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra3090b27eCtx struct {
	v0     *testing.T
	v1     *store.Session
	v2     store.Summary
	v3     store.Summary
	defers []func()
}

func (__ractx *_ra3090b27eCtx) _ra3090b27eStep1() {
	__ractx.v1 = &store.Session{Events: []store.Event{{Type: "todo",
		Items: []store.TodoItem{{Content: "write", Status: "pending"}}},
		{Type: "notice", Content: "the world was rolled back"},
		{Type: "message", Role: "assistant", Input: 10, Cached: 2, Output: 5}}}
}
func (__ractx *_ra3090b27eCtx) _ra3090b27eStep2() {
	__ractx.v2 = store.Summarize(__ractx.v1)
}
func (__ractx *_ra3090b27eCtx) _ra3090b27eCond4() bool {
	return _raAny(func() bool {
		return __ractx.v2.Turns != 1
	}, func() bool {
		return __ractx.v2.Input != 10
	}, func() bool {
		return __ractx.v2.Output != 5
	})
}
func (__ractx *_ra3090b27eCtx) _ra3090b27eStep6() {
	__ractx.v0.Fatalf("summary = %+v", __ractx.v2)
}
func (__ractx *_ra3090b27eCtx) _ra3090b27eThen5() {
	__ractx._ra3090b27eStep6()
}
func (__ractx *_ra3090b27eCtx) _ra3090b27eIf3() {
	if __ractx._ra3090b27eCond4() {
		__ractx._ra3090b27eThen5()
	}
}
func (__ractx *_ra3090b27eCtx) _ra3090b27eStep7() {
	__ractx.v3 = store.Summarize(&store.Session{Events: []store.Event{{Type: "todo",
		Items: []store.TodoItem{{Content: "write", Status: "pending"}}}, {Type: "notice", Content: "aside"}}})
}
func (__ractx *_ra3090b27eCtx) _ra3090b27eCond9() bool {
	return _raAny(func() bool {
		return __ractx.v3.Turns != 0
	}, func() bool {
		return __ractx.v3.Input != 0
	}, func() bool {
		return __ractx.v3.Output != 0
	})
}
func (__ractx *_ra3090b27eCtx) _ra3090b27eStep11() {
	__ractx.v0.Fatalf("asides only, yet they were counted in the summary: %+v", __ractx.v3)
}
func (__ractx *_ra3090b27eCtx) _ra3090b27eThen10() {
	__ractx._ra3090b27eStep11()
}
func (__ractx *_ra3090b27eCtx) _ra3090b27eIf8() {
	if __ractx._ra3090b27eCond9() {
		__ractx._ra3090b27eThen10()
	}
}
func (__ractx *_ra3090b27eCtx) execute() {
	__ractx._ra3090b27eStep1()
	__ractx._ra3090b27eStep2()
	__ractx._ra3090b27eIf3()
	__ractx._ra3090b27eStep7()
	__ractx._ra3090b27eIf8()
}

var _ra3090b27eReturn = &struct{}{}

type _ra3090b27eLoop struct {
	id        int
	breakLoop bool
}

func _ra3090b27eRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra3090b27eRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra3090b27eReturn {
		panic(value)
	}
}
