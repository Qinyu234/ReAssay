package agent

import (
	"context"
	"reassay/llm"
	"strings"
	"testing"
)

var _racfd0e025Return = &struct{}{}

type _racfd0e025Loop struct {
	id        int
	breakLoop bool
}

func _racfd0e025RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _racfd0e025RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _racfd0e025Return {
		panic(value)
	}
}
func _racfd0e025RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _racfd0e025RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _racfd0e025RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_racfd0e025Loop)
	if !_racfd0e025LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _racfd0e025LoopMatches(signal _racfd0e025Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _racfd0e025All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _racfd0e025Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunOneBadArgumentsDoNotPanic(t *testing.T) {
	__ractx := &_raf1247a64Ctx{v0: t}
	defer func() {
		value := recover()
		_raf1247a64RecoverReturn(value)
	}()
	defer func() {
		_raf1247a64RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raf1247a64Ctx struct {
	v0     *testing.T
	v1     *fakeExec
	v2     *fakeToolbox
	v3     *Runner
	v4     string
	v5     Result
	defers []func()
	t7     []string
}

func (__ractx *_raf1247a64Ctx) _raf1247a64Step1() {
	__ractx.v1 = &fakeExec{}
}
func (__ractx *_raf1247a64Ctx) _raf1247a64Step2() {
	__ractx.v2 = &fakeToolbox{}
}
func (__ractx *_raf1247a64Ctx) _raf1247a64Step3() {
	__ractx.v3 = &Runner{Exec: __ractx.v1, Tools: __ractx.v2}
}
func (__ractx *_raf1247a64Ctx) _raf1247a64RangeValue5() {
	__ractx.t7 = []string{"bash", "read", "write", "edit", "todo"}
}
func (__ractx *_raf1247a64Ctx) _raf1247a64Step7() {
	__ractx.v5 = __ractx.v3.runOne(context.Background(), llm.ToolCall{Name: __ractx.v4, Arguments: `{`})
}
func (__ractx *_raf1247a64Ctx) _raf1247a64Cond9() bool {
	return !strings.Contains(__ractx.v5.Output, "cannot parse arguments")
}
