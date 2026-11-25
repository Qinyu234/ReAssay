package llm

import "strings"

func encodeOpenAIResponses(req Request, stream bool) ([]byte, string, error) {
	var b strings.Builder
	for i, m := range req.Messages {
		if i > 0 {
			b.WriteString("\n\n")
		}
		b.WriteString(m.Role)
		b.WriteString(": ")
		b.WriteString(m.Text)
	}
	body, err := marshal(openAIResponsesBody{Model: req.Model,
		Input: b.String(), Instructions: req.System, MaxTokens: req.MaxTokens, Stream: stream})
	return body, "/responses", err
}
func decodeOpenAIResponses(raw []byte) (result1 *Response, result2 error) {
	__ractx := &_ra7095542aCtx{v0: raw}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra7095542aRecoverReturn(value)
	}()
	defer func() {
		_ra7095542aRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7095542aCtx struct {
	v0 []byte
	t1 *Response
	t2 error
	v3 openAIResponsesReply
	v4 error
	v5 strings.Builder
	v6 struct {
		Type    string "json:\"type\""
		Content []struct {
			Type string "json:\"type\""
			Text string "json:\"text\""
		} "json:\"content\""
	}
	v7 struct {
		Type string "json:\"type\""
		Text string "json:\"text\""
	}
	v8     int
	defers []func()
	t10    []struct {
		Type    string "json:\"type\""
		Content []struct {
			Type string "json:\"type\""
			Text string "json:\"text\""
		} "json:\"content\""
	}
	t11 []struct {
		Type string "json:\"type\""
		Text string "json:\"text\""
	}
}

func (__ractx *_ra7095542aCtx) _ra7095542aCond2() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra7095542aCtx) _ra7095542aIfInit3() {
	__ractx.v4 = decodeJSON(__ractx.v0, &__ractx.v3)
}
func (__ractx *_ra7095542aCtx) _ra7095542aThen4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_ra7095542aReturn)
	}
}
func (__ractx *_ra7095542aCtx) _ra7095542aIf1() {
	__ractx._ra7095542aIfInit3()
	if __ractx._ra7095542aCond2() {
		__ractx._ra7095542aThen4()
	}
}
func (__ractx *_ra7095542aCtx) _ra7095542aRangeValue6() {
	__ractx.t10 = __ractx.v3.Output
}
func (__ractx *_ra7095542aCtx) _ra7095542aCond9() bool {
	return __ractx.v6.Type != "message"
}
func (__ractx *_ra7095542aCtx) _ra7095542aThen10() {
	panic(_ra7095542aLoop{id: 1, breakLoop: false})
}
