package llm

import "context"

func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep1() {
	__ractx.v1, __ractx.v2 = fake(__ractx.v0,
		"{\n\t\t\"modelVersion\":\"gemini-x\",\n\t\t\"candidates\":[{\"content\":{\""+
			"parts\":[{\"text\":\"here\"}]}}],\n\t\t\"usageMetadata\":{\"promptToken"+
			"Count\":100,\"candidatesTokenCount\":5,\"thoughtsTokenCount\":2,\""+"cachedContentTokenCount\":64}\n\t}",
	)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep2() {
	register(__ractx.v0, "test-gem", __ractx.v1.URL, Gemini, authGoogle)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep3() {
	__ractx.v3 = 0.2
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep4() {
	__ractx.v4, __ractx.v5 = Call(context.Background(), client(),
		Request{Provider: "test-gem", Model: "gemini-x",
			System: "you are an assistant", Messages: []Message{{Role: "user",
				Text: "are you there"}, {Role: "assistant", Text: "here"},
				{Role: "user", Text: "fine"}}, MaxTokens: 256, Temperature: &__ractx.v3})
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbCond6() bool {
	return __ractx.v5 != nil
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep8() {
	__ractx.v0.Fatal(__ractx.v5)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbThen7() {
	__ractx._ra1d21d0fbStep8()
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbIf5() {
	if __ractx._ra1d21d0fbCond6() {
		__ractx._ra1d21d0fbThen7()
	}
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbCond10() bool {
	return __ractx.v2.path != "/models/gemini-x:generateContent"
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep12() {
	__ractx.v0.Fatalf("path = %q", __ractx.v2.path)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbThen11() {
	__ractx._ra1d21d0fbStep12()
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbIf9() {
	if __ractx._ra1d21d0fbCond10() {
		__ractx._ra1d21d0fbThen11()
	}
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbCond14() bool {
	return __ractx.v2.header.Get("x-goog-api-key") != "sk-test"
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep16() {
	__ractx.v0.Fatalf("auth header is wrong: %v", __ractx.v2.header)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbThen15() {
	__ractx._ra1d21d0fbStep16()
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbIf13() {
	if __ractx._ra1d21d0fbCond14() {
		__ractx._ra1d21d0fbThen15()
	}
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep17() {
	__ractx.v6 = decodeBody(__ractx.v0, __ractx.v2.body)
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbCond19() bool {
	return __ractx.v6["systemInstruction"] == nil
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbStep21() {
	__ractx.v0.Fatal("system should be placed in systemInstruction")
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbThen20() {
	__ractx._ra1d21d0fbStep21()
}
func (__ractx *_ra1d21d0fbCtx) _ra1d21d0fbIf18() {
	if __ractx._ra1d21d0fbCond19() {
		__ractx._ra1d21d0fbThen20()
	}
}
