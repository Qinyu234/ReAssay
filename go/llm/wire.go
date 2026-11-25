package llm

import "fmt"

func encode(w Wire, req Request, stream bool) (body []byte, path string, err error) {
	__ractx := &_ra5282bf88Ctx{v0: w, v1: req, v2: stream}
	defer func() {
		value := recover()
		body = __ractx.v3
		path = __ractx.v4
		err = __ractx.v5
		_ra5282bf88RecoverReturn(value)
	}()
	defer func() {
		_ra5282bf88RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra5282bf88Ctx struct {
	v0     Wire
	v1     Request
	v2     bool
	v3     []byte
	v4     string
	v5     error
	defers []func()
	t7     Wire
}

func (__ractx *_ra5282bf88Ctx) _ra5282bf88Cond2() bool {
	return len(__ractx.v1.Tools) > 0 && __ractx.v0 != OpenAIChat
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88Then3() {
	{
		__ractx.v3, __ractx.v4, __ractx.v5 = nil, "",
			fmt.Errorf("tool calls currently support only the openai shape (%s is not implemented yet)", __ractx.v0)
		panic(_ra5282bf88Return)
	}
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88If1() {
	if __ractx._ra5282bf88Cond2() {
		__ractx._ra5282bf88Then3()
	}
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88Case5() bool {
	return __ractx.t7 == OpenAIChat
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88CaseBody6() {
	{
		__ractx.v3, __ractx.v4, __ractx.v5 = encodeOpenAIChat(__ractx.v1, __ractx.v2)
		panic(_ra5282bf88Return)
	}
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88Case7() bool {
	return __ractx.t7 == OpenAIResponses
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88CaseBody8() {
	{
		__ractx.v3, __ractx.v4, __ractx.v5 = encodeOpenAIResponses(__ractx.v1, __ractx.v2)
		panic(_ra5282bf88Return)
	}
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88Case9() bool {
	return __ractx.t7 == Anthropic
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88CaseBody10() {
	{
		__ractx.v3, __ractx.v4, __ractx.v5 = encodeAnthropic(__ractx.v1, __ractx.v2)
		panic(_ra5282bf88Return)
	}
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88Case11() bool {
	return __ractx.t7 == Gemini
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88CaseBody12() {
	{
		__ractx.v3, __ractx.v4, __ractx.v5 = encodeGemini(__ractx.v1, __ractx.v2)
		panic(_ra5282bf88Return)
	}
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88SwitchDefault13() {
	{
		__ractx.v3, __ractx.v4, __ractx.v5 = nil, "", fmt.Errorf("unknown wire %q", __ractx.v0)
		panic(_ra5282bf88Return)
	}
}
func (__ractx *_ra5282bf88Ctx) _ra5282bf88Case14() {
	if __ractx._ra5282bf88Case11() {
		__ractx._ra5282bf88CaseBody12()
		return
	} else {
		__ractx._ra5282bf88SwitchDefault13()
	}
}
