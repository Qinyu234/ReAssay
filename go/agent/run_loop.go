package agent

import (
	"context"
	"fmt"
	"reassay/llm"
	"time"
)

func (r *Runner) run(ctx context.Context, req llm.Request, steps, budget int) (result1 *llm.Response, result2 error) {
	__ractx := &_ra812e9cb1Ctx{v0: r, v1: ctx, v2: req, v3: steps, v4: budget}
	defer func() {
		value := recover()
		result1 = __ractx.t5
		result2 = __ractx.t6
		_ra812e9cb1RecoverReturn(value)
	}()
	defer func() {
		_ra812e9cb1RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra812e9cb1Ctx struct {
	v0     *Runner
	v1     context.Context
	v2     llm.Request
	v3     int
	v4     int
	t5     *llm.Response
	t6     error
	v7     llm.Usage
	v8     time.Duration
	v9     int
	v10    *llm.Response
	v11    error
	v12    llm.ToolCall
	v13    Result
	defers []func()
	t15    []llm.ToolCall
}

func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Init2() {
	__ractx.v9 = 0
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Cond3() bool {
	return __ractx.v9 < __ractx.v3
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Step5() {
	__ractx.v10, __ractx.v11 = llm.Stream(__ractx.v1, __ractx.v0.Client, __ractx.v2, __ractx.v0.OnText)
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Cond7() bool {
	return __ractx.v11 != nil
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Then8() {
	{
		__ractx.t5, __ractx.t6 = nil, __ractx.v11
		panic(_ra812e9cb1Return)
	}
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1If6() {
	if __ractx._ra812e9cb1Cond7() {
		__ractx._ra812e9cb1Then8()
	}
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Step9() {
	__ractx.v7.Input += __ractx.v10.Usage.Input
	__ractx.v7.CacheRead += __ractx.v10.Usage.CacheRead
	__ractx.v7.CacheWrite += __ractx.v10.Usage.CacheWrite
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Step10() {
	__ractx.v7.Output += __ractx.v10.Usage.Output
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Cond12() bool {
	return __ractx.v7.Output > __ractx.v4
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Step14() {
	__ractx.v0.Transcript = __ractx.v2.Messages
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Then13() {
	__ractx._ra812e9cb1Step14()
	{
		__ractx.t5, __ractx.t6 = nil, fmt.Errorf("token budget exhausted")
		panic(_ra812e9cb1Return)
	}
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1If11() {
	if __ractx._ra812e9cb1Cond12() {
		__ractx._ra812e9cb1Then13()
	}
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Cond16() bool {
	return __ractx.v8 == 0
}
func (__ractx *_ra812e9cb1Ctx) _ra812e9cb1Step18() {
	__ractx.v8 = __ractx.v10.TTFT
}
