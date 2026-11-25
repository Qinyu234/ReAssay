package llm

func (__ractx *_ra6afced61Ctx) _ra6afced61Step1() {
	__ractx.v1, __ractx.v2 = sse(__ractx.v0,
		[]string{"event: response.created\n" + `data: {"type":"response.created"}` + "\n\n",
			"event: response.output_text.delta\n" + `data: {"type":"response.output_text.delta","delta":"an"}` + "\n\n",
			"event: response.output_text.delta\n" +
				`data: {"type":"response.output_text.delta","delta":"swer"}` + "\n\n",
			"event: response.completed\n" +
				("data: {\"type\":\"response.completed\",\"response\":{\"model\":\"gpt-" +
					"x\",\"usage\":{\"input_tokens\":50,\"output_tokens\":2,\"input_token" +
					"s_details\":{\"cached_tokens\":32},\"output_tokens_details\":{\"re" + "asoning_tokens\":1}}}}") + "\n\n"})
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Step2() {
	register(__ractx.v0, "t-resp", __ractx.v1.URL, OpenAIResponses, authBearer)
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Step3() {
	__ractx.v3, __ractx.v4 = streamInto(__ractx.v0, "t-resp", nil)
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Cond5() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Step7() {
	__ractx.v0.Fatal(__ractx.v4)
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Then6() {
	__ractx._ra6afced61Step7()
}
func (__ractx *_ra6afced61Ctx) _ra6afced61If4() {
	if __ractx._ra6afced61Cond5() {
		__ractx._ra6afced61Then6()
	}
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Cond9() bool {
	return __ractx.v3.Text != "answer"
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Step11() {
	__ractx.v0.Fatalf("text = %q", __ractx.v3.Text)
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Then10() {
	__ractx._ra6afced61Step11()
}
func (__ractx *_ra6afced61Ctx) _ra6afced61If8() {
	if __ractx._ra6afced61Cond9() {
		__ractx._ra6afced61Then10()
	}
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Cond13() bool {
	return _raAny(func() bool {
		return __ractx.v3.Usage.Input != 18
	}, func() bool {
		return __ractx.v3.Usage.CacheRead != 32
	}, func() bool {
		return __ractx.v3.Usage.Output != 2
	})
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Step15() {
	__ractx.v0.Fatalf("usage is not aligned: %+v", __ractx.v3.Usage)
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Then14() {
	__ractx._ra6afced61Step15()
}
func (__ractx *_ra6afced61Ctx) _ra6afced61If12() {
	if __ractx._ra6afced61Cond13() {
		__ractx._ra6afced61Then14()
	}
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Cond17() bool {
	return __ractx.v3.Usage.Reasoning != 1
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Step19() {
	__ractx.v0.Fatalf("streaming Responses reasoning tokens were not parsed: %+v", __ractx.v3.Usage)
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Then18() {
	__ractx._ra6afced61Step19()
}
func (__ractx *_ra6afced61Ctx) _ra6afced61If16() {
	if __ractx._ra6afced61Cond17() {
		__ractx._ra6afced61Then18()
	}
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Step20() {
	__ractx.v5 = decodeBody(__ractx.v0, __ractx.v2.body)
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Cond22() bool {
	return __ractx.v5["stream"] != true
}
func (__ractx *_ra6afced61Ctx) _ra6afced61Step24() {
	__ractx.v0.Fatal("streaming was not requested")
}
