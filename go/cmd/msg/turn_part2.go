package main

import (
	"reassay/agent"
	"reassay/llm"
)

func (__ractx *_radab29ab2Ctx) _radab29ab2Step15() {
	__ractx.v5.Messages = append(__ractx.v5.Messages, llm.Message{Role: "user", Text: __ractx.v1})
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Cond17() bool {
	return __ractx.v0.tools
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Step19() {
	__ractx.v5.Tools = agent.Tools()
}
func (__ractx *_radab29ab2Ctx) _radab29ab2Then18() {
	__ractx._radab29ab2Step19()
}
func (__ractx *_radab29ab2Ctx) _radab29ab2If16() {
	if __ractx._radab29ab2Cond17() {
		__ractx._radab29ab2Then18()
	}
}
func (__ractx *_radab29ab2Ctx) execute() {
	__ractx._radab29ab2Step1()
	__ractx._radab29ab2If2()
	__ractx._radab29ab2Range6()
	__ractx._radab29ab2Step15()
	__ractx._radab29ab2If16()
	{
		__ractx.t4 = __ractx.v5
		panic(_radab29ab2Return)
	}
}

var _radab29ab2Return = &struct{}{}

type _radab29ab2Loop struct {
	id        int
	breakLoop bool
}

func _radab29ab2RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _radab29ab2RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _radab29ab2Return {
		panic(value)
	}
}
func _radab29ab2RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _radab29ab2RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _radab29ab2RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_radab29ab2Loop)
	if !_radab29ab2LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _radab29ab2LoopMatches(signal _radab29ab2Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _radab29ab2All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _radab29ab2Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
