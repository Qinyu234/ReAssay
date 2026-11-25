package llm

import (
	"fmt"
	"strings"
)

func (__ractx *_ra7095542aCtx) _ra7095542aIf8() {
	if __ractx._ra7095542aCond9() {
		__ractx._ra7095542aThen10()
	}
}
func (__ractx *_ra7095542aCtx) _ra7095542aRangeValue12() {
	__ractx.t11 = __ractx.v6.Content
}
func (__ractx *_ra7095542aCtx) _ra7095542aCond15() bool {
	return __ractx.v7.Type == "output_text"
}
func (__ractx *_ra7095542aCtx) _ra7095542aStep17() {
	__ractx.v5.WriteString(__ractx.v7.Text)
}
func (__ractx *_ra7095542aCtx) _ra7095542aThen16() {
	__ractx._ra7095542aStep17()
}
func (__ractx *_ra7095542aCtx) _ra7095542aIf14() {
	if __ractx._ra7095542aCond15() {
		__ractx._ra7095542aThen16()
	}
}
func (__ractx *_ra7095542aCtx) _ra7095542aLoop13() {
	__ractx._ra7095542aIf14()
}
func (__ractx *_ra7095542aCtx) _ra7095542aRange11() {
	__ractx._ra7095542aRangeValue12()
	for _, __ractx.v7 = range __ractx.t11 {
		if _ra7095542aRunLoop(2, func() {
			__ractx._ra7095542aLoop13()
		}) {
			return
		}
	}
}
func (__ractx *_ra7095542aCtx) _ra7095542aLoop7() {
	__ractx._ra7095542aIf8()
	__ractx._ra7095542aRange11()
}
func (__ractx *_ra7095542aCtx) _ra7095542aRange5() {
	__ractx._ra7095542aRangeValue6()
	for _, __ractx.v6 = range __ractx.t10 {
		if _ra7095542aRunLoop(1, func() {
			__ractx._ra7095542aLoop7()
		}) {
			return
		}
	}
}
func (__ractx *_ra7095542aCtx) _ra7095542aCond19() bool {
	return __ractx.v5.Len() == 0
}
func (__ractx *_ra7095542aCtx) _ra7095542aThen20() {
	{
		__ractx.t1, __ractx.t2 = nil, fmt.Errorf("response has no output_text: %s", snippet(__ractx.v0))
		panic(_ra7095542aReturn)
	}
}
func (__ractx *_ra7095542aCtx) _ra7095542aIf18() {
	if __ractx._ra7095542aCond19() {
		__ractx._ra7095542aThen20()
	}
}
func (__ractx *_ra7095542aCtx) _ra7095542aStep21() {
	__ractx.v8 = __ractx.v3.Usage.InputTokensDetails.CachedTokens
}
func (__ractx *_ra7095542aCtx) execute() {
	{
		__ractx.v3 = *new(openAIResponsesReply)
	}
	__ractx._ra7095542aIf1()
	{
		__ractx.v5 = *new(strings.Builder)
	}
	__ractx._ra7095542aRange5()
	__ractx._ra7095542aIf18()
	__ractx._ra7095542aStep21()
	{
		__ractx.t1, __ractx.t2 = &Response{Text: __ractx.v5.String(),
			Model: __ractx.v3.Model,
			Usage: Usage{Input: nonneg(__ractx.v3.Usage.InputTokens - __ractx.v8),
				CacheRead: __ractx.v8, Output: __ractx.v3.Usage.OutputTokens,
				Reasoning: __ractx.v3.Usage.OutputTokensDetails.ReasoningTokens}}, nil
		panic(_ra7095542aReturn)
	}
}

var _ra7095542aReturn = &struct{}{}
