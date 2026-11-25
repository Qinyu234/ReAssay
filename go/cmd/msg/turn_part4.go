package main

import (
	"fmt"
	"reassay/llm"
	"time"
)

func (__ractx *_raecdeaefbCtx) _raecdeaefbCond16() bool {
	return __ractx.v16 == nil
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbStep18() {
	fmt.Println()
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbThen17() {
	__ractx._raecdeaefbStep18()
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbIf15() {
	if __ractx._raecdeaefbCond16() {
		__ractx._raecdeaefbThen17()
	}
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbThen13() {
	__ractx._raecdeaefbStep14()
	__ractx._raecdeaefbIf15()
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9,
			__ractx.t10 = __ractx.v15, nil, nil, time.Since(__ractx.v5), __ractx.v16
		panic(_raecdeaefbReturn)
	}
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbIf11() {
	if __ractx._raecdeaefbCond12() {
		__ractx._raecdeaefbThen13()
	}
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbStep19() {
	__ractx.v17, __ractx.v18 = llm.Call(__ractx.v0, __ractx.v3, __ractx.v2)
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbCond21() bool {
	return __ractx.v18 == nil
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbStep23() {
	fmt.Println(__ractx.v17.Text)
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbThen22() {
	__ractx._raecdeaefbStep23()
}
func (__ractx *_raecdeaefbCtx) _raecdeaefbIf20() {
	if __ractx._raecdeaefbCond21() {
		__ractx._raecdeaefbThen22()
	}
}
func (__ractx *_raecdeaefbCtx) execute() {
	__ractx._raecdeaefbIf1()
	__ractx._raecdeaefbIf11()
	__ractx._raecdeaefbStep19()
	__ractx._raecdeaefbIf20()
	{
		__ractx.t6, __ractx.t7, __ractx.t8, __ractx.t9,
			__ractx.t10 = __ractx.v17, nil, nil, time.Since(__ractx.v5), __ractx.v18
		panic(_raecdeaefbReturn)
	}
}

var _raecdeaefbReturn = &struct{}{}

type _raecdeaefbLoop struct {
	id        int
	breakLoop bool
}

func _raecdeaefbRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _raecdeaefbRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _raecdeaefbReturn {
		panic(value)
	}
}
func _raecdeaefbRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _raecdeaefbRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _raecdeaefbRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raecdeaefbLoop)
	if !_raecdeaefbLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
