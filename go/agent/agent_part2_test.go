package agent

import (
	"context"
	"reassay/llm"
)

func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step4() {
	__ractx.v5, __ractx.v6 = __ractx.v4.Run(context.Background(),
		llm.Request{Provider: __ractx.v1.URL, Model: "m",
			Messages: []llm.Message{{Role: "user", Text: "look at the current directory"}}, Tools: []llm.Tool{BashTool()}})
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Cond6() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step8() {
	__ractx.v0.Fatal(__ractx.v6)
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Then7() {
	__ractx._ra2e40c336Step8()
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336If5() {
	if __ractx._ra2e40c336Cond6() {
		__ractx._ra2e40c336Then7()
	}
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Cond10() bool {
	return __ractx.v5.Text != "done"
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step12() {
	__ractx.v0.Fatalf("final text = %q", __ractx.v5.Text)
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Then11() {
	__ractx._ra2e40c336Step12()
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336If9() {
	if __ractx._ra2e40c336Cond10() {
		__ractx._ra2e40c336Then11()
	}
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Cond14() bool {
	return len(__ractx.v3.commands) != 1 || __ractx.v3.commands[0] != "echo hi"
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step16() {
	__ractx.v0.Fatalf("command was assembled incorrectly: %v", __ractx.v3.commands)
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Then15() {
	__ractx._ra2e40c336Step16()
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336If13() {
	if __ractx._ra2e40c336Cond14() {
		__ractx._ra2e40c336Then15()
	}
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Cond18() bool {
	return len(*__ractx.v2) != 2
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step20() {
	__ractx.v0.Fatalf("expected two requests, got %d", len(*__ractx.v2))
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Then19() {
	__ractx._ra2e40c336Step20()
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336If17() {
	if __ractx._ra2e40c336Cond18() {
		__ractx._ra2e40c336Then19()
	}
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step21() {
	__ractx.v7 = (*__ractx.v2)[1]["messages"].([]any)
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Cond23() bool {
	return len(__ractx.v7) != 3
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Step25() {
	__ractx.v0.Fatalf("second round should have 3 messages, got %d: %v", len(__ractx.v7), __ractx.v7)
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336Then24() {
	__ractx._ra2e40c336Step25()
}
func (__ractx *_ra2e40c336Ctx) _ra2e40c336If22() {
	if __ractx._ra2e40c336Cond23() {
		__ractx._ra2e40c336Then24()
	}
}
