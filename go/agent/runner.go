package agent

import (
	"context"
	"fmt"
	"reassay/llm"
)

func (r *Runner) Run(ctx context.Context, req llm.Request) (result1 *llm.Response, result2 error) {
	__ractx := &_rabf420a39Ctx{v0: r, v1: ctx, v2: req}
	defer func() {
		value := recover()
		result1 = __ractx.t3
		result2 = __ractx.t4
		_rabf420a39RecoverReturn(value)
	}()
	defer func() {
		_rabf420a39RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rabf420a39Ctx struct {
	v0     *Runner
	v1     context.Context
	v2     llm.Request
	t3     *llm.Response
	t4     error
	v5     int
	v6     int
	defers []func()
}

func (__ractx *_rabf420a39Ctx) _rabf420a39Cond2() bool {
	return __ractx.v0.Exec == nil
}
func (__ractx *_rabf420a39Ctx) _rabf420a39Then3() {
	{
		__ractx.t3, __ractx.t4 = nil, fmt.Errorf("no executor: tool calls cannot be dispatched")
		panic(_rabf420a39Return)
	}
}
func (__ractx *_rabf420a39Ctx) _rabf420a39If1() {
	if __ractx._rabf420a39Cond2() {
		__ractx._rabf420a39Then3()
	}
}
func (__ractx *_rabf420a39Ctx) _rabf420a39Step4() {
	__ractx.v5 = __ractx.v0.MaxSteps
}
func (__ractx *_rabf420a39Ctx) _rabf420a39Cond6() bool {
	return __ractx.v5 <= 0
}
func (__ractx *_rabf420a39Ctx) _rabf420a39Step8() {
	__ractx.v5 = 24
}
func (__ractx *_rabf420a39Ctx) _rabf420a39Then7() {
	__ractx._rabf420a39Step8()
}
func (__ractx *_rabf420a39Ctx) _rabf420a39If5() {
	if __ractx._rabf420a39Cond6() {
		__ractx._rabf420a39Then7()
	}
}
func (__ractx *_rabf420a39Ctx) _rabf420a39Step9() {
	__ractx.v6 = __ractx.v0.MaxOutputTokens
}
func (__ractx *_rabf420a39Ctx) _rabf420a39Cond11() bool {
	return __ractx.v6 <= 0
}
func (__ractx *_rabf420a39Ctx) _rabf420a39Step13() {
	__ractx.v6 = 32000
}
func (__ractx *_rabf420a39Ctx) _rabf420a39Then12() {
	__ractx._rabf420a39Step13()
}
func (__ractx *_rabf420a39Ctx) _rabf420a39If10() {
	if __ractx._rabf420a39Cond11() {
		__ractx._rabf420a39Then12()
	}
}
func (__ractx *_rabf420a39Ctx) execute() {
	__ractx._rabf420a39If1()
	__ractx._rabf420a39Step4()
	__ractx._rabf420a39If5()
	__ractx._rabf420a39Step9()
	__ractx._rabf420a39If10()
	{
		__ractx.t3, __ractx.t4 = __ractx.v0.run(__ractx.v1, __ractx.v2, __ractx.v5, __ractx.v6)
		panic(_rabf420a39Return)
	}
}

var _rabf420a39Return = &struct{}{}

type _rabf420a39Loop struct {
	id        int
	breakLoop bool
}
