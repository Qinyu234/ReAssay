package llm

import (
	"fmt"
	"strings"
)

type geminiReply struct {
	ModelVersion string `json:"modelVersion"`
	Candidates   []struct {
		Content struct {
			Parts []geminiPart `json:"parts"`
		} `json:"content"`
		FinishReason string `json:"finishReason"`
	} `json:"candidates"`
	UsageMetadata *geminiUsage `json:"usageMetadata"`
}

func decodeGemini(raw []byte) (result1 *Response, result2 error) {
	__ractx := &_raf7021db3Ctx{v0: raw}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_raf7021db3RecoverReturn(value)
	}()
	defer func() {
		_raf7021db3RunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _raf7021db3Ctx struct {
	v0     []byte
	t1     *Response
	t2     error
	v3     geminiReply
	v4     error
	v5     strings.Builder
	v6     geminiPart
	v7     *Response
	defers []func()
	t9     []geminiPart
}

func (__ractx *_raf7021db3Ctx) _raf7021db3Cond2() bool {
	return __ractx.v4 != nil
}
func (__ractx *_raf7021db3Ctx) _raf7021db3IfInit3() {
	__ractx.v4 = decodeJSON(__ractx.v0, &__ractx.v3)
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Then4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_raf7021db3Return)
	}
}
func (__ractx *_raf7021db3Ctx) _raf7021db3If1() {
	__ractx._raf7021db3IfInit3()
	if __ractx._raf7021db3Cond2() {
		__ractx._raf7021db3Then4()
	}
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Cond6() bool {
	return len(__ractx.v3.Candidates) == 0
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Then7() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("response has no candidates: %s", snippet(__ractx.v0))
		panic(_raf7021db3Return)
	}
}
func (__ractx *_raf7021db3Ctx) _raf7021db3If5() {
	if __ractx._raf7021db3Cond6() {
		__ractx._raf7021db3Then7()
	}
}
func (__ractx *_raf7021db3Ctx) _raf7021db3RangeValue9() {
	__ractx.t9 = __ractx.v3.Candidates[0].Content.Parts
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Cond12() bool {
	return __ractx.v6.Thought
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Then13() {
	panic(_raf7021db3Loop{id: 1, breakLoop: false})
}
func (__ractx *_raf7021db3Ctx) _raf7021db3If11() {
	if __ractx._raf7021db3Cond12() {
		__ractx._raf7021db3Then13()
	}
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Step14() {
	__ractx.v5.WriteString(__ractx.v6.Text)
}
func (__ractx *_raf7021db3Ctx) _raf7021db3Loop10() {
	__ractx._raf7021db3If11()
	__ractx._raf7021db3Step14()
}
