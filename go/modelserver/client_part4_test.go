package modelserver_test

import (
	"context"
	"reassay/modelserver"
)

func (__ractx *_ra1032227dCtx) _ra1032227dStep3() {
	__ractx.v3.tool = &modelserver.ToolCall{ID: "call-01", Name: "bash", Arguments: `{"command":"echo two > a.txt"}`}
}
func (__ractx *_ra1032227dCtx) _ra1032227dStep4() {
	__ractx.v3.mu.Unlock()
}
func (__ractx *_ra1032227dCtx) _ra1032227dStep5() {
	__ractx.v4 = &modelserver.Client{BaseURL: __ractx.v1.URL, Token: __ractx.v2, HTTP: __ractx.v1.Client()}
}
func (__ractx *_ra1032227dCtx) _ra1032227dStep6() {
	__ractx.v5, __ractx.v6 = __ractx.v4.Chat(context.Background(),
		modelserver.ChatRequest{ID: modelserver.NewRequestID(),
			Provider: __ractx.v3.srv.URL, Model: "fake-1", Messages: []modelserver.Message{{Role: "user", Text: "go ahead"}}})
}
func (__ractx *_ra1032227dCtx) _ra1032227dCond8() bool {
	return __ractx.v6 != nil
}
func (__ractx *_ra1032227dCtx) _ra1032227dStep10() {
	__ractx.v0.Fatalf("call failed: %v", __ractx.v6)
}
func (__ractx *_ra1032227dCtx) _ra1032227dThen9() {
	__ractx._ra1032227dStep10()
}
func (__ractx *_ra1032227dCtx) _ra1032227dIf7() {
	if __ractx._ra1032227dCond8() {
		__ractx._ra1032227dThen9()
	}
}
func (__ractx *_ra1032227dCtx) _ra1032227dCond12() bool {
	return len(__ractx.v5.ToolCalls) != 1
}
func (__ractx *_ra1032227dCtx) _ra1032227dStep14() {
	__ractx.v0.Fatalf("tool call count %d, want 1", len(__ractx.v5.ToolCalls))
}
func (__ractx *_ra1032227dCtx) _ra1032227dThen13() {
	__ractx._ra1032227dStep14()
}
func (__ractx *_ra1032227dCtx) _ra1032227dIf11() {
	if __ractx._ra1032227dCond12() {
		__ractx._ra1032227dThen13()
	}
}
func (__ractx *_ra1032227dCtx) _ra1032227dStep15() {
	__ractx.v7 = __ractx.v5.ToolCalls[0]
}
func (__ractx *_ra1032227dCtx) _ra1032227dCond17() bool {
	return _raAny(func() bool {
		return __ractx.v7.ID != "call-01"
	}, func() bool {
		return __ractx.v7.Name !=
			"bash"
	}, func() bool {
		return __ractx.v7.Arguments != `{"command":"echo two > a.txt"}`
	})
}
func (__ractx *_ra1032227dCtx) _ra1032227dStep19() {
	__ractx.v0.Fatalf("tool call = %+v", __ractx.v7)
}
func (__ractx *_ra1032227dCtx) _ra1032227dThen18() {
	__ractx._ra1032227dStep19()
}
func (__ractx *_ra1032227dCtx) _ra1032227dIf16() {
	if __ractx._ra1032227dCond17() {
		__ractx._ra1032227dThen18()
	}
}
func (__ractx *_ra1032227dCtx) execute() {
	__ractx._ra1032227dStep1()
	__ractx._ra1032227dStep2()
	__ractx._ra1032227dStep3()
	__ractx._ra1032227dStep4()
	__ractx._ra1032227dStep5()
	__ractx._ra1032227dStep6()
	__ractx._ra1032227dIf7()
	__ractx._ra1032227dIf11()
	__ractx._ra1032227dStep15()
	__ractx._ra1032227dIf16()
}

var _ra1032227dReturn = &struct{}{}

type _ra1032227dLoop struct {
	id        int
	breakLoop bool
}
