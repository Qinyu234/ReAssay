package llm

import (
	"context"
	"strings"
)

func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep1() {
	__ractx.v1, __ractx.v2 = fake(__ractx.v0,
		"{\n\t\t\"model\":\"gpt-x\",\n\t\t\"output\":[{\"type\":\"reasoning\"},{\"type"+
			"\":\"message\",\"content\":[\n\t\t\t{\"type\":\"output_text\",\"text\":\"an\""+
			"},{\"type\":\"output_text\",\"text\":\"swer\"}]}],\n\t\t\"usage\":{\"input"+
			"_tokens\":50,\"output_tokens\":2,\"input_tokens_details\":{\"cache"+
			"d_tokens\":32},\n\t\t         \"output_tokens_details\":{\"reasonin"+"g_tokens\":1}}\n\t}")
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep2() {
	register(__ractx.v0, "test-resp", __ractx.v1.URL, OpenAIResponses, authBearer)
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep3() {
	__ractx.v3, __ractx.v4 = Call(context.Background(), client(),
		Request{Provider: "test-resp", Model: "gpt-x",
			System: "you are an assistant", Messages: []Message{{Role: "user", Text: "question"}}})
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dCond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dThen6() {
	__ractx._ra3acacb3dStep7()
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dIf4() {
	if __ractx._ra3acacb3dCond5() {
		__ractx._ra3acacb3dThen6()
	}
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dCond9() bool {
	return __ractx.v2.path != "/responses"
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep11() {
	__ractx.v0.Fatalf("path = %q", __ractx.v2.path)
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dThen10() {
	__ractx._ra3acacb3dStep11()
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dIf8() {
	if __ractx._ra3acacb3dCond9() {
		__ractx._ra3acacb3dThen10()
	}
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep12() {
	__ractx.v5 = decodeBody(__ractx.v0, __ractx.v2.body)
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dCond14() bool {
	return __ractx.v5["instructions"] != "you are an assistant"
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep16() {
	__ractx.v0.Fatalf("instructions = %v", __ractx.v5["instructions"])
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dThen15() {
	__ractx._ra3acacb3dStep16()
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dIf13() {
	if __ractx._ra3acacb3dCond14() {
		__ractx._ra3acacb3dThen15()
	}
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dCond18() bool {
	return !strings.Contains(__ractx.v5["input"].(string), "question")
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dStep20() {
	__ractx.v0.Fatalf("input = %v", __ractx.v5["input"])
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dThen19() {
	__ractx._ra3acacb3dStep20()
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dIf17() {
	if __ractx._ra3acacb3dCond18() {
		__ractx._ra3acacb3dThen19()
	}
}
func (__ractx *_ra3acacb3dCtx) _ra3acacb3dCond22() bool {
	return __ractx.v3.Text != "answer"
}
