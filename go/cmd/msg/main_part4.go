package main

import (
	"context"
	"fmt"
	"reassay/bash"
	"reassay/filesystem"
	"reassay/hlc"
	"reassay/llm"
	"reassay/store"
	"reassay/world"
	"time"
)

func runTurn(ctx context.Context, opts msgOptions, workspace, text string, session *store.Session) error {
	manager, chain, err := openToolWorld(opts, workspace)
	if err != nil {
		return err
	}
	history := session.History()
	messages := session.Messages()
	environmentNotice(opts, session, chain, &text)
	req := buildRequest(opts, text, withTodo(opts.system, session), messages)
	client := llm.NewClient()
	start := time.Now()
	ctx, cancel := context.WithTimeout(ctx, 300*time.Second)
	defer cancel()
	resp, transcript, fsResults, elapsed, err := callModel(callModelArgs{ctx: ctx,
		opts: opts, req: req, client: client, manager: manager, start: start})
	return logTurn(logTurnArgs{session: session, history: history,
		messages: messages, text: text, resp: resp, transcript: transcript,
		fsResults: fsResults, elapsed: elapsed, err: err, raw: opts.raw})
}
func openToolWorld(opts msgOptions, workspace string) (result1 *filesystem.Manager,
	result2 *world.Chain, result3 error) {
	__ractx := &_ra3c49b9b6Ctx{v0: opts, v1: workspace}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra3c49b9b6RecoverReturn(value)
	}()
	defer func() {
		_ra3c49b9b6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra3c49b9b6Ctx struct {
	v0     msgOptions
	v1     string
	t2     *filesystem.Manager
	t3     *world.Chain
	t4     error
	v5     *world.World
	v6     error
	v7     *world.Chain
	v8     bash.Mount
	v9     *filesystem.Manager
	v10    *hlc.Clock
	defers []func()
}

func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Cond2() bool {
	return !__ractx.v0.tools
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Then3() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil, nil
		panic(_ra3c49b9b6Return)
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6If1() {
	if __ractx._ra3c49b9b6Cond2() {
		__ractx._ra3c49b9b6Then3()
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Step4() {
	__ractx.v5, __ractx.v6 = world.Open(".")
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Cond6() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Then7() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil, fmt.Errorf("cannot open world: %w", __ractx.v6)
		panic(_ra3c49b9b6Return)
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6If5() {
	if __ractx._ra3c49b9b6Cond6() {
		__ractx._ra3c49b9b6Then7()
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Step8() {
	__ractx.v7, __ractx.v6 = world.OpenChain(__ractx.v5.State())
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Cond10() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6Then11() {
	{
		__ractx.t2, __ractx.t3, __ractx.t4 = nil, nil, fmt.Errorf("cannot open command chain: %w", __ractx.v6)
		panic(_ra3c49b9b6Return)
	}
}
func (__ractx *_ra3c49b9b6Ctx) _ra3c49b9b6If9() {
	if __ractx._ra3c49b9b6Cond10() {
		__ractx._ra3c49b9b6Then11()
	}
}
