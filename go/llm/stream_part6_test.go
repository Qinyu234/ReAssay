package llm

import (
	"net/http/httptest"
	"testing"
)

func _ra5e6d3592RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra5e6d3592Loop)
	if !_ra5e6d3592LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra5e6d3592LoopMatches(signal _ra5e6d3592Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra5e6d3592All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra5e6d3592Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func TestAnthropicDeltaWithoutInputKeepsIt(t *testing.T) {
	srv, _ := sse(t,
		[]string{"event: message_start\n" +
			("data: {\"type\":\"message_start\",\"message\":{\"usage\":{\"input_tok" +
				"ens\":12,\"cache_read_input_tokens\":900}}}") + "\n\n",
			"event: content_block_delta\n" +
				`data: {"type":"content_block_delta","delta":{"type":"text_delta","text":"O"}}` + "\n\n",
			"event: message_delta\n" + `data: {"type":"message_delta","usage":{"output_tokens":3}}` + "\n\n"})
	register(t, "t-ant2", srv.URL, Anthropic, authAnthropic)
	resp, err := streamInto(t, "t-ant2", nil)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Usage.Input != 12 {
		t.Fatalf("input tokens were zeroed: %+v", resp.Usage)
	}
}
func TestStreamGemini(t *testing.T) {
	__ractx := &_ra91e8087fCtx{v0: t}
	defer func() {
		value := recover()
		_ra91e8087fRecoverReturn(value)
	}()
	defer func() {
		_ra91e8087fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra91e8087fCtx struct {
	v0     *testing.T
	v1     *httptest.Server
	v2     *capture
	v3     *Response
	v4     error
	defers []func()
}

func (__ractx *_ra91e8087fCtx) _ra91e8087fStep1() {
	__ractx.v1, __ractx.v2 = sse(__ractx.v0,
		[]string{"data: {\"modelVersion\":\"gemini-x\",\"candidates\":[{\"content\":{\"" +
			"parts\":[{\"text\":\"thinking\",\"thought\":true}]}}]}" + "\n\n",
			"data: {\"modelVersion\":\"gemini-x\",\"candidates\":[{\"content\":{\"" +
				"parts\":[{\"text\":\"here\"}]}}]}" + "\n\n",
			"data: {\"candidates\":[{\"content\":{\"parts\":[{\"text\":\"!\"}]}}],\"" +
				"usageMetadata\":{\"promptTokenCount\":100,\"candidatesTokenCount" +
				"\":5,\"thoughtsTokenCount\":40,\"cachedContentTokenCount\":64}}" + "\n\n"})
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fStep2() {
	register(__ractx.v0, "t-gem", __ractx.v1.URL, Gemini, authGoogle)
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fStep3() {
	__ractx.v3, __ractx.v4 = streamInto(__ractx.v0, "t-gem", nil)
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fStep7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fThen6() {
	__ractx._ra91e8087fStep7()
}
func (__ractx *_ra91e8087fCtx) _ra91e8087fIf4() {
	if __ractx._ra91e8087fCond5() {
		__ractx._ra91e8087fThen6()
	}
}
