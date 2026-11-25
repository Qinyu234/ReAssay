package llm

import (
	"net/http/httptest"
	"testing"
)

func _ra88efbd90Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestStreamAnthropic(t *testing.T) {
	__ractx := &_ra5e6d3592Ctx{v0: t}
	defer func() {
		value := recover()
		_ra5e6d3592RecoverReturn(value)
	}()
	defer func() {
		_ra5e6d3592RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra5e6d3592Ctx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *capture
	v3     *Response
	v4     error
	v5     map[string]any
	defers []func()
}

func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Step1() {
	__ractx.v1, __ractx.v2 = sse(__ractx.v0,
		[]string{"event: message_start\n" +
			("data: {\"type\":\"message_start\",\"message\":{\"model\":\"claude-x\"," +
				"\"usage\":{\"input_tokens\":12,\"cache_read_input_tokens\":900}}}") + "\n\n",
			"event: content_block_start\n" + `data: {"type":"content_block_start","index":0}` + "\n\n",
			"event: content_block_delta\n" +
				`data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"O"}}` + "\n\n",
			"event: content_block_delta\n" +
				`data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"K"}}` + "\n\n",
			"event: message_delta\n" + `data: {"type":"message_delta","usage":{"output_tokens":3}}` + "\n\n",
			"event: message_stop\n" + `data: {"type":"message_stop"}` + "\n\n"})
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Step2() {
	register(__ractx.v0, "t-ant", __ractx.v1.URL, Anthropic, authAnthropic)
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Step3() {
	__ractx.v3, __ractx.v4 = streamInto(__ractx.v0, "t-ant", nil)
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Step7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Then6() {
	__ractx._ra5e6d3592Step7()
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592If4() {
	if __ractx._ra5e6d3592Cond5() {
		__ractx._ra5e6d3592Then6()
	}
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Cond9() bool {
	return __ractx.v3.Text != "OK"
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Step11() {
	__ractx.v0.Fatalf("text = %q", __ractx.v3.Text)
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Then10() {
	__ractx._ra5e6d3592Step11()
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592If8() {
	if __ractx._ra5e6d3592Cond9() {
		__ractx._ra5e6d3592Then10()
	}
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Cond13() bool {
	return __ractx.v3.Model != "claude-x"
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Step15() {
	__ractx.v0.Fatalf("model = %q", __ractx.v3.Model)
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592Then14() {
	__ractx._ra5e6d3592Step15()
}
func (__ractx *_ra5e6d3592Ctx) _ra5e6d3592If12() {
	if __ractx._ra5e6d3592Cond13() {
		__ractx._ra5e6d3592Then14()
	}
}
