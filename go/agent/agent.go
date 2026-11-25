package agent

import (
	"context"
	"reassay/filesystem"
	"strings"
)

type Executor interface {
	Run(ctx context.Context, command, call string) Result
}
type FS struct{ Manager *filesystem.Manager }

func (f FS) Run(ctx context.Context, command, call string) (result1 Result) {
	__ractx := &_rae1a80bf5Ctx{v0: f, v1: ctx, v2: command, v3: call}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		_rae1a80bf5RecoverReturn(value)
	}()
	defer func() {
		_rae1a80bf5RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _rae1a80bf5Ctx struct {
	v0     FS
	v1     context.Context
	v2     string
	v3     string
	t4     Result
	v5     filesystem.Reply
	v6     Result
	defers []func()
}

func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Step1() {
	__ractx.v5 = __ractx.v0.Manager.Run(__ractx.v1, __ractx.v2, __ractx.v3)
	__ractx.v6 = truncate(__ractx.v5.Output)
	__ractx.v6.Wall = __ractx.v5.Wall
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Step2() {
	__ractx.v6.ExitCode = __ractx.v5.Exit
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Step3() {
	__ractx.v6.Seq = __ractx.v5.Seq
	__ractx.v6.Changed = __ractx.v5.Changed
	__ractx.v6.Group = __ractx.v5.Group
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Step4() {
	__ractx.v6.Atoms = __ractx.v5.Atoms
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Step5() {
	__ractx.v6.Cwd = __ractx.v5.Cwd
	__ractx.v6.Reads = __ractx.v5.Reads
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Cond7() bool {
	return __ractx.v5.Err != nil
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Cond10() bool {
	return __ractx.v6.Output != "" && !strings.HasSuffix(__ractx.v6.Output, "\n")
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Step12() {
	__ractx.v6.Output += "\n"
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Then11() {
	__ractx._rae1a80bf5Step12()
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5If9() {
	if __ractx._rae1a80bf5Cond10() {
		__ractx._rae1a80bf5Then11()
	}
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Step13() {
	__ractx.v6.Output += __ractx.v5.Err.Error()
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5Then8() {
	__ractx._rae1a80bf5If9()
	__ractx._rae1a80bf5Step13()
}
func (__ractx *_rae1a80bf5Ctx) _rae1a80bf5If6() {
	if __ractx._rae1a80bf5Cond7() {
		__ractx._rae1a80bf5Then8()
	}
}
