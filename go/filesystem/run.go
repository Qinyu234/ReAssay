package filesystem

import (
	"context"
	"reassay/bash"
	"reassay/codemode"
	"time"
)

func (m *Manager) Run(ctx context.Context, script, call string) Reply {
	program, err := codemode.Compile(m.mount.Owner, script)
	if err != nil {
		return Reply{Err: bash.HideHostRootWorld(m.world, err), Exit: 1}
	}
	return m.RunProgram(ctx, program, call)
}
func (m *Manager) RunProgram(ctx context.Context, program *codemode.Program, call string) (result1 Reply) {
	__ractx := &_ra257a6f4dCtx{v0: m, v1: ctx, v2: program, v3: call}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_ra257a6f4dRecoverReturn(value)
	}()
	defer func() {
		_ra257a6f4dRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra257a6f4dCtx struct {
	v0     *Manager
	v1     context.Context
	v2     *codemode.Program
	v3     string
	t4     Reply
	v5     time.Time
	v6     *bash.Script
	v7     []codemode.Stage
	v8     error
	defers []func()
}

func (__ractx *_ra257a6f4dCtx) _ra257a6f4dStep1() {
	__ractx.v5 = time.Now()
	__ractx.v6, __ractx.v7, __ractx.v8 = __ractx.v0.prepareProgram(__ractx.v2)
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dCond3() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dThen4() {
	{
		__ractx.t4 = failureReply(Reply{}, __ractx.v5, bash.HideHostRootWorld(__ractx.v0.world, __ractx.v8), 1)
		panic(_ra257a6f4dReturn)
	}
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dIf2() {
	if __ractx._ra257a6f4dCond3() {
		__ractx._ra257a6f4dThen4()
	}
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dCond6() bool {
	return len(__ractx.v6.Atoms) == 0
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dThen7() {
	{
		__ractx.t4 = Reply{Wall: time.Since(__ractx.v5)}
		panic(_ra257a6f4dReturn)
	}
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dIf5() {
	if __ractx._ra257a6f4dCond6() {
		__ractx._ra257a6f4dThen7()
	}
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dCond9() bool {
	return programWrites(__ractx.v6.Atoms)
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dStep11() {
	__ractx.v0.call.Lock()
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dThen10() {
	__ractx._ra257a6f4dStep11()
	{
		deferFn := __ractx.v0.call.Unlock
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dIf8() {
	if __ractx._ra257a6f4dCond9() {
		__ractx._ra257a6f4dThen10()
	}
}
func (__ractx *_ra257a6f4dCtx) _ra257a6f4dStep12() {
	__ractx.v0.barrier()
}
