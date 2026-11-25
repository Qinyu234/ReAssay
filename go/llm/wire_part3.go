package llm

import "fmt"

func decode(w Wire, raw []byte) (result1 *Response, result2 error) {
	__ractx := &_ra13e78329Ctx{v0: w, v1: raw}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		_ra13e78329RecoverReturn(value)
	}()
	defer func() {
		_ra13e78329RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra13e78329Ctx struct {
	v0     Wire
	v1     []byte
	t2     *Response
	t3     error
	defers []func()
	t5     Wire
}

func (__ractx *_ra13e78329Ctx) _ra13e78329Case2() bool {
	return __ractx.t5 == OpenAIChat
}
func (__ractx *_ra13e78329Ctx) _ra13e78329CaseBody3() {
	{
		__ractx.t2, __ractx.t3 = decodeOpenAIChat(__ractx.v1)
		panic(_ra13e78329Return)
	}
}
func (__ractx *_ra13e78329Ctx) _ra13e78329Case4() bool {
	return __ractx.t5 == OpenAIResponses
}
func (__ractx *_ra13e78329Ctx) _ra13e78329CaseBody5() {
	{
		__ractx.t2, __ractx.t3 = decodeOpenAIResponses(__ractx.v1)
		panic(_ra13e78329Return)
	}
}
func (__ractx *_ra13e78329Ctx) _ra13e78329Case6() bool {
	return __ractx.t5 == Anthropic
}
func (__ractx *_ra13e78329Ctx) _ra13e78329CaseBody7() {
	{
		__ractx.t2, __ractx.t3 = decodeAnthropic(__ractx.v1)
		panic(_ra13e78329Return)
	}
}
func (__ractx *_ra13e78329Ctx) _ra13e78329Case8() bool {
	return __ractx.t5 == Gemini
}
func (__ractx *_ra13e78329Ctx) _ra13e78329CaseBody9() {
	{
		__ractx.t2, __ractx.t3 = decodeGemini(__ractx.v1)
		panic(_ra13e78329Return)
	}
}
func (__ractx *_ra13e78329Ctx) _ra13e78329SwitchDefault10() {
	{
		__ractx.t2, __ractx.t3 = nil, fmt.Errorf("unknown wire %q", __ractx.v0)
		panic(_ra13e78329Return)
	}
}
func (__ractx *_ra13e78329Ctx) _ra13e78329Case11() {
	if __ractx._ra13e78329Case8() {
		__ractx._ra13e78329CaseBody9()
		return
	} else {
		__ractx._ra13e78329SwitchDefault10()
	}
}
func (__ractx *_ra13e78329Ctx) _ra13e78329Case12() {
	if __ractx._ra13e78329Case6() {
		__ractx._ra13e78329CaseBody7()
		return
	} else {
		__ractx._ra13e78329Case11()
	}
}
func (__ractx *_ra13e78329Ctx) _ra13e78329Case13() {
	if __ractx._ra13e78329Case4() {
		__ractx._ra13e78329CaseBody5()
		return
	} else {
		__ractx._ra13e78329Case12()
	}
}
