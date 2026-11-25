package cases

import (
	"context"
	"fmt"
	"io"
	"os/exec"
)

type runCommandsArgs struct {
	ctx     context.Context
	dir     string
	plan    Plan
	variant Variant
	out     io.Writer
	report  *Report
}

func runCommands(args runCommandsArgs) (result1 error) {
	__ractx := &_raf7075cd0Ctx{v0: args.ctx, v1: args.dir, v2: args.plan, v3: args.variant, v4: args.out, v5: args.report}
	defer func() {
		value := recover()
		result1 = __ractx.t6
		_raf7075cd0RecoverReturn(value)
	}()
	defer func() {
		_raf7075cd0RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf7075cd0Ctx struct {
	v0     context.Context
	v1     string
	v2     Plan
	v3     Variant
	v4     io.Writer
	v5     *Report
	t6     error
	v7     Command
	v8     CommandResult
	v9     error
	v10    int
	v11    string
	v12    error
	defers []func()
	t14    []Command
}

func (__ractx *_raf7075cd0Ctx) _raf7075cd0RangeValue2() {
	__ractx.t14 = __ractx.v3.Commands
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Step4() {
	__ractx.v8 = CommandResult{Name: __ractx.v7.Name, Program: __ractx.v7.Argv[0]}
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Cond6() bool {
	return __ractx.v7.Optional
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Cond9() bool {
	return __ractx.v9 != nil
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0IfInit10() {
	_, __ractx.v9 = exec.LookPath(__ractx.v7.Argv[0])
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Step12() {
	__ractx.v8.Status = "skipped"
	__ractx.v8.Output = "tsc is not installed"
	__ractx.v5.Commands = append(__ractx.v5.Commands, __ractx.v8)
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Cond14() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Step16() {
	fmt.Fprintln(__ractx.v4, "  skip "+__ractx.v7.Name+": tsc is not installed")
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Then15() {
	__ractx._raf7075cd0Step16()
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0If13() {
	if __ractx._raf7075cd0Cond14() {
		__ractx._raf7075cd0Then15()
	}
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Then11() {
	__ractx._raf7075cd0Step12()
	__ractx._raf7075cd0If13()
	panic(_raf7075cd0Loop{id: 1, breakLoop: false})
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0If8() {
	__ractx._raf7075cd0IfInit10()
	if __ractx._raf7075cd0Cond9() {
		__ractx._raf7075cd0Then11()
	}
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Then7() {
	__ractx._raf7075cd0If8()
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0If5() {
	if __ractx._raf7075cd0Cond6() {
		__ractx._raf7075cd0Then7()
	}
}
func (__ractx *_raf7075cd0Ctx) _raf7075cd0Cond18() bool {
	return __ractx.v4 != nil
}
