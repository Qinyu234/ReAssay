package agent

import (
	"context"
	"reassay/llm"
	"testing"
)

func _ra2e8af91dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2e8af91dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunOneDispatchesEveryTool(t *testing.T) {
	__ractx := &_ra1e79f6c6Ctx{v0: t}
	defer func() {
		value := recover()
		_ra1e79f6c6RecoverReturn(value)
	}()
	defer func() {
		_ra1e79f6c6RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra1e79f6c6Ctx struct {
	v0     *testing.T
	v1     *fakeExec
	v2     *fakeToolbox
	v3     *Runner
	v4     func(name string, args string) Result
	v5     Result
	v6     []string
	defers []func()
}

func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step1() {
	__ractx.v1 = &fakeExec{}
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step2() {
	__ractx.v2 = &fakeToolbox{}
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step3() {
	__ractx.v3 = &Runner{Exec: __ractx.v1, Tools: __ractx.v2}
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step4() {
	__ractx.v4 = func(name, args string) Result {
		return __ractx.v3.runOne(context.Background(), llm.ToolCall{Name: name, Arguments: args})
	}
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Cond6() bool {
	return __ractx.v5.Output != "" && __ractx.v5.ExitCode != 0
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6IfInit7() {
	__ractx.v5 = __ractx.v4("bash", `{"command":"echo hi"}`)
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step9() {
	__ractx.v0.Fatalf("bash: %+v", __ractx.v5)
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Then8() {
	__ractx._ra1e79f6c6Step9()
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6If5() {
	__ractx._ra1e79f6c6IfInit7()
	if __ractx._ra1e79f6c6Cond6() {
		__ractx._ra1e79f6c6Then8()
	}
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Cond11() bool {
	return len(__ractx.v1.commands) != 1 || __ractx.v1.commands[0] != "echo hi"
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step13() {
	__ractx.v0.Fatalf("bash did not go through Executor: %v", __ractx.v1.commands)
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Then12() {
	__ractx._ra1e79f6c6Step13()
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6If10() {
	if __ractx._ra1e79f6c6Cond11() {
		__ractx._ra1e79f6c6Then12()
	}
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step14() {
	__ractx.v4("read", `{"path":"a.txt"}`)
}
func (__ractx *_ra1e79f6c6Ctx) _ra1e79f6c6Step15() {
	__ractx.v4("write", `{"path":"a.txt","content":"hi"}`)
}
