package llm

import (
	"context"
	"net/http/httptest"
	"testing"
)

func _ra39aae050Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAnthropicCall(t *testing.T) {
	__ractx := &_rafca5724cCtx{v0: t}
	defer func() {
		value := recover()
		_rafca5724cRecoverReturn(value)
	}()
	defer func() {
		_rafca5724cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _rafca5724cCtx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *capture
	v3     *Response
	v4     error
	v5     map[string]any
	defers []func()
}

func (__ractx *_rafca5724cCtx) _rafca5724cStep1() {
	__ractx.v1, __ractx.v2 = fake(__ractx.v0,
		"{\n\t\t\"model\":\"claude-x\",\n\t\t\"content\":[{\"type\":\"text\",\"text\":\""+
			"O\"},{\"type\":\"text\",\"text\":\"K\"}],\n\t\t\"usage\":{\"input_tokens\":1"+
			"2,\"output_tokens\":3,\"cache_read_input_tokens\":900}\n\t}")
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep2() {
	register(__ractx.v0, "test-anth", __ractx.v1.URL, Anthropic, authAnthropic)
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep3() {
	__ractx.v3, __ractx.v4 = Call(context.Background(), client(),
		Request{Provider: "test-anth", Model: "claude-x",
			System: "you are an assistant", Messages: []Message{{Role: "user", Text: "are you there"}}})
}
func (__ractx *_rafca5724cCtx) _rafca5724cCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_rafca5724cCtx) _rafca5724cThen6() {
	__ractx._rafca5724cStep7()
}
func (__ractx *_rafca5724cCtx) _rafca5724cIf4() {
	if __ractx._rafca5724cCond5() {
		__ractx._rafca5724cThen6()
	}
}
func (__ractx *_rafca5724cCtx) _rafca5724cCond9() bool {
	return __ractx.v2.path != "/messages"
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep11() {
	__ractx.v0.Fatalf("path = %q", __ractx.v2.path)
}
func (__ractx *_rafca5724cCtx) _rafca5724cThen10() {
	__ractx._rafca5724cStep11()
}
func (__ractx *_rafca5724cCtx) _rafca5724cIf8() {
	if __ractx._rafca5724cCond9() {
		__ractx._rafca5724cThen10()
	}
}
func (__ractx *_rafca5724cCtx) _rafca5724cCond13() bool {
	return __ractx.v2.header.Get("x-api-key") != "sk-test"
}
func (__ractx *_rafca5724cCtx) _rafca5724cStep15() {
	__ractx.v0.Fatalf("auth header is wrong: %v", __ractx.v2.header)
}
func (__ractx *_rafca5724cCtx) _rafca5724cThen14() {
	__ractx._rafca5724cStep15()
}
