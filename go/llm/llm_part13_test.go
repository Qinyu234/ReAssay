package llm

import (
	"context"
	"testing"
)

func (__ractx *_ra9cc0d9f4Ctx) _ra9cc0d9f4If3() {
	if __ractx._ra9cc0d9f4Cond4() {
		__ractx._ra9cc0d9f4Then5()
	}
}
func (__ractx *_ra9cc0d9f4Ctx) _ra9cc0d9f4Cond8() bool {
	return __ractx.v2.path != "/chat/completions" || __ractx.v3.Text != "ok"
}
func (__ractx *_ra9cc0d9f4Ctx) _ra9cc0d9f4Step10() {
	__ractx.v0.Fatalf("path %q or text %q is wrong", __ractx.v2.path, __ractx.v3.Text)
}
func (__ractx *_ra9cc0d9f4Ctx) _ra9cc0d9f4Then9() {
	__ractx._ra9cc0d9f4Step10()
}
func (__ractx *_ra9cc0d9f4Ctx) _ra9cc0d9f4If7() {
	if __ractx._ra9cc0d9f4Cond8() {
		__ractx._ra9cc0d9f4Then9()
	}
}
func (__ractx *_ra9cc0d9f4Ctx) execute() {
	__ractx._ra9cc0d9f4Step1()
	__ractx._ra9cc0d9f4Step2()
	__ractx._ra9cc0d9f4If3()
	__ractx._ra9cc0d9f4If7()
}

var _ra9cc0d9f4Return = &struct{}{}

type _ra9cc0d9f4Loop struct {
	id        int
	breakLoop bool
}

func _ra9cc0d9f4RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _ra9cc0d9f4RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra9cc0d9f4Return {
		panic(value)
	}
}
func _ra9cc0d9f4RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra9cc0d9f4RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra9cc0d9f4RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra9cc0d9f4Loop)
	if !_ra9cc0d9f4LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra9cc0d9f4LoopMatches(signal _ra9cc0d9f4Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra9cc0d9f4All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra9cc0d9f4Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestEmptyRequestIsRefused(t *testing.T) {
	c := client()
	if _, err := Call(context.Background(), c, Request{Provider: "deepseek",
		Messages: []Message{{Role: "user", Text: "x"}}}); err == nil {
		t.Fatal("a request without a model was accepted")
	}
	if _, err := Call(context.Background(), c, Request{Provider: "deepseek", Model: "m"}); err == nil {
		t.Fatal("a request without messages was accepted")
	}
}
