package agent

import (
	"context"
	"reassay/llm"
	"strings"
)

func (__ractx *_rafc970db3Ctx) _rafc970db3IfInit6() {
	_, __ractx.v5 = __ractx.v4.Run(context.Background(),
		llm.Request{Provider: __ractx.v1.URL, Model: "m",
			Messages: []llm.Message{{Role: "user", Text: "x"}}, Tools: []llm.Tool{BashTool()}})
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Step8() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Then7() {
	__ractx._rafc970db3Step8()
}
func (__ractx *_rafc970db3Ctx) _rafc970db3If4() {
	__ractx._rafc970db3IfInit6()
	if __ractx._rafc970db3Cond5() {
		__ractx._rafc970db3Then7()
	}
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Cond10() bool {
	return len(__ractx.v3.commands) != 0
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Step12() {
	__ractx.v0.Fatal("malformed arguments must not trigger execution")
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Then11() {
	__ractx._rafc970db3Step12()
}
func (__ractx *_rafc970db3Ctx) _rafc970db3If9() {
	if __ractx._rafc970db3Cond10() {
		__ractx._rafc970db3Then11()
	}
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Step13() {
	__ractx.v6 = (*__ractx.v2)[1]["messages"].([]any)
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Step14() {
	__ractx.v7, _ = __ractx.v6[2].(map[string]any)
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Cond16() bool {
	return !strings.Contains(__ractx.v7["content"].(string), "cannot parse arguments")
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Step18() {
	__ractx.v0.Fatalf("error was not returned to the model: %v", __ractx.v7["content"])
}
func (__ractx *_rafc970db3Ctx) _rafc970db3Then17() {
	__ractx._rafc970db3Step18()
}
func (__ractx *_rafc970db3Ctx) _rafc970db3If15() {
	if __ractx._rafc970db3Cond16() {
		__ractx._rafc970db3Then17()
	}
}
func (__ractx *_rafc970db3Ctx) execute() {
	__ractx._rafc970db3Step1()
	__ractx._rafc970db3Step2()
	__ractx._rafc970db3Step3()
	__ractx._rafc970db3If4()
	__ractx._rafc970db3If9()
	__ractx._rafc970db3Step13()
	__ractx._rafc970db3Step14()
	__ractx._rafc970db3If15()
}

var _rafc970db3Return = &struct{}{}

type _rafc970db3Loop struct {
	id        int
	breakLoop bool
}

func _rafc970db3RunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rafc970db3RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rafc970db3Return {
		panic(value)
	}
}
