package agent

import (
	"context"
	"reassay/llm"
	"strings"
	"testing"
)

func _ra1e79f6c6Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunOnePassesToolCallID(t *testing.T) {
	__ractx := &_racfd0e025Ctx{v0: t}
	defer func() {
		value := recover()
		_racfd0e025RecoverReturn(value)
	}()
	defer func() {
		_racfd0e025RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _racfd0e025Ctx struct {
	v0     *testing.T
	v1     *fakeExec
	v2     *fakeToolbox
	v3     *Runner
	v4     []string
	defers []func()
}

func (__ractx *_racfd0e025Ctx) _racfd0e025Step1() {
	__ractx.v1 = &fakeExec{}
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Step2() {
	__ractx.v2 = &fakeToolbox{}
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Step3() {
	__ractx.v3 = &Runner{Exec: __ractx.v1, Tools: __ractx.v2}
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Step4() {
	__ractx.v3.runOne(context.Background(), llm.ToolCall{ID: "call_bash",
		Name: "bash", Arguments: `{"command":"echo hi"}`})
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Step5() {
	__ractx.v3.runOne(context.Background(), llm.ToolCall{ID: "call_write",
		Name: "write", Arguments: `{"path":"a.txt","content":"hi"}`})
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Step6() {
	__ractx.v3.runOne(context.Background(), llm.ToolCall{ID: "call_edit",
		Name: "edit", Arguments: `{"path":"a.txt","old":"a","new":"b"}`})
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Cond8() bool {
	return len(__ractx.v1.calls) != 1 || __ractx.v1.calls[0] != "call_bash"
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Step10() {
	__ractx.v0.Fatalf("Executor received call = %v, want [call_bash]", __ractx.v1.calls)
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Then9() {
	__ractx._racfd0e025Step10()
}
func (__ractx *_racfd0e025Ctx) _racfd0e025If7() {
	if __ractx._racfd0e025Cond8() {
		__ractx._racfd0e025Then9()
	}
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Step11() {
	__ractx.v4 = []string{"call_write", "call_edit"}
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Cond13() bool {
	return strings.Join(__ractx.v2.callIDs, ",") != strings.Join(__ractx.v4, ",")
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Step15() {
	__ractx.v0.Fatalf("Toolbox received call = %v, want %v", __ractx.v2.callIDs, __ractx.v4)
}
func (__ractx *_racfd0e025Ctx) _racfd0e025Then14() {
	__ractx._racfd0e025Step15()
}
func (__ractx *_racfd0e025Ctx) _racfd0e025If12() {
	if __ractx._racfd0e025Cond13() {
		__ractx._racfd0e025Then14()
	}
}
func (__ractx *_racfd0e025Ctx) execute() {
	__ractx._racfd0e025Step1()
	__ractx._racfd0e025Step2()
	__ractx._racfd0e025Step3()
	__ractx._racfd0e025Step4()
	__ractx._racfd0e025Step5()
	__ractx._racfd0e025Step6()
	__ractx._racfd0e025If7()
	__ractx._racfd0e025Step11()
	__ractx._racfd0e025If12()
}
