package llm

import "strings"

func encodeAnthropic(req Request, stream bool) ([]byte, string, error) {
	max := req.MaxTokens
	if max == 0 {
		max = 1024
	}
	msgs := make([]chatMessage, 0, len(req.Messages))
	for _, m := range req.Messages {
		msgs = append(msgs, chatMessage{Role: m.Role, Content: m.Text})
	}
	body, err := marshal(anthropicBody{Model: req.Model,
		MaxTokens: max, System: req.System, Messages: msgs, Temperature: req.Temperature, Stream: stream})
	return body, "/messages", err
}
func decodeAnthropic(raw []byte) (result1 *Response, result2 error) {
	__ractx := &_ra8ae708adCtx{v0: raw}
	defer func() {
		value := recover()
		result1 = __ractx.t1
		result2 = __ractx.t2
		_ra8ae708adRecoverReturn(value)
	}()
	defer func() {
		_ra8ae708adRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8ae708adCtx struct {
	v0 []byte
	t1 *Response
	t2 error
	v3 anthropicReply
	v4 error
	v5 strings.Builder
	v6 struct {
		Type string "json:\"type\""
		Text string "json:\"text\""
	}
	defers []func()
	t8     []struct {
		Type string "json:\"type\""
		Text string "json:\"text\""
	}
}

func (__ractx *_ra8ae708adCtx) _ra8ae708adCond2() bool {
	return __ractx.v4 != nil
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adIfInit3() {
	__ractx.v4 = decodeJSON(__ractx.v0, &__ractx.v3)
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adThen4() {
	{
		__ractx.t1, __ractx.t2 = nil, __ractx.v4
		panic(_ra8ae708adReturn)
	}
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adIf1() {
	__ractx._ra8ae708adIfInit3()
	if __ractx._ra8ae708adCond2() {
		__ractx._ra8ae708adThen4()
	}
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adRangeValue6() {
	__ractx.t8 = __ractx.v3.Content
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adCond9() bool {
	return __ractx.v6.Type == "text"
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adStep11() {
	__ractx.v5.WriteString(__ractx.v6.Text)
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adThen10() {
	__ractx._ra8ae708adStep11()
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adIf8() {
	if __ractx._ra8ae708adCond9() {
		__ractx._ra8ae708adThen10()
	}
}
func (__ractx *_ra8ae708adCtx) _ra8ae708adLoop7() {
	__ractx._ra8ae708adIf8()
}
