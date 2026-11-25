package agent

import (
	"context"
	"reassay/llm"
	"strings"
	"testing"
)

func (__ractx *_ra4040b74Ctx) _ra4040b74Step9() {
	_, __ractx.v5 = __ractx.v4.Run(context.Background(),
		llm.Request{Provider: __ractx.v3.URL, Model: "m",
			Messages: []llm.Message{{Role: "user", Text: "x"}}, Tools: []llm.Tool{BashTool()}})
}
func (__ractx *_ra4040b74Ctx) _ra4040b74Cond11() bool {
	return __ractx.v5 == nil || !strings.Contains(__ractx.v5.Error(), "3 tool-call steps")
}
func (__ractx *_ra4040b74Ctx) _ra4040b74Step13() {
	__ractx.v0.Fatalf("should stop because of the step limit, got %v", __ractx.v5)
}
func (__ractx *_ra4040b74Ctx) _ra4040b74Then12() {
	__ractx._ra4040b74Step13()
}
func (__ractx *_ra4040b74Ctx) _ra4040b74If10() {
	if __ractx._ra4040b74Cond11() {
		__ractx._ra4040b74Then12()
	}
}
func (__ractx *_ra4040b74Ctx) execute() {
	__ractx._ra4040b74Step1()
	__ractx._ra4040b74Range2()
	__ractx._ra4040b74Step6()
	__ractx._ra4040b74Step7()
	__ractx._ra4040b74Step8()
	__ractx._ra4040b74Step9()
	__ractx._ra4040b74If10()
}

var _ra4040b74Return = &struct{}{}

type _ra4040b74Loop struct {
	id        int
	breakLoop bool
}

func _ra4040b74RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra4040b74RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra4040b74Return {
		panic(value)
	}
}
func _ra4040b74RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra4040b74RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra4040b74RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra4040b74Loop)
	if !_ra4040b74LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra4040b74LoopMatches(signal _ra4040b74Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra4040b74All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra4040b74Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestRunNeedsExecutor(t *testing.T) {
	r := &Runner{Client: &llm.Client{}}
	if _, err := r.Run(context.Background(), llm.Request{}); err == nil {
		t.Fatal("run proceeded without an executor")
	}
}
