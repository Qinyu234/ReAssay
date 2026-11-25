package llm

func toChatMessage(m Message) chatMessage {
	cm := chatMessage{Role: m.Role, Content: m.Text, ToolCallID: m.ToolCallID}
	for _, tc := range m.ToolCalls {
		var c chatToolCall
		c.ID = tc.ID
		c.Type = "function"
		c.Function.Name = tc.Name
		c.Function.Arguments = tc.Arguments
		cm.ToolCalls = append(cm.ToolCalls, c)
	}
	return cm
}
func encodeOpenAIChat(req Request, stream bool) (result1 []byte, result2 string, result3 error) {
	__ractx := &_ra7e198a3fCtx{v0: req, v1: stream}
	defer func() {
		value := recover()
		result1 = __ractx.t2
		result2 = __ractx.t3
		result3 = __ractx.t4
		_ra7e198a3fRecoverReturn(value)
	}()
	defer func() {
		_ra7e198a3fRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra7e198a3fCtx struct {
	v0     Request
	v1     bool
	t2     []byte
	t3     string
	t4     error
	v5     []chatMessage
	v6     Message
	v7     openAIChatBody
	v8     Tool
	v9     chatTool
	v10    []byte
	v11    error
	defers []func()
	t13    []Message
	t14    []Tool
}

func (__ractx *_ra7e198a3fCtx) _ra7e198a3fStep1() {
	__ractx.v5 = make([]chatMessage, 0, len(__ractx.v0.Messages)+1)
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fCond3() bool {
	return __ractx.v0.System != ""
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fStep5() {
	__ractx.v5 = append(__ractx.v5, chatMessage{Role: "system", Content: __ractx.v0.System})
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fThen4() {
	__ractx._ra7e198a3fStep5()
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fIf2() {
	if __ractx._ra7e198a3fCond3() {
		__ractx._ra7e198a3fThen4()
	}
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fRangeValue7() {
	__ractx.t13 = __ractx.v0.Messages
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fStep9() {
	__ractx.v5 = append(__ractx.v5, toChatMessage(__ractx.v6))
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fLoop8() {
	__ractx._ra7e198a3fStep9()
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fRange6() {
	__ractx._ra7e198a3fRangeValue7()
	for _, __ractx.v6 = range __ractx.t13 {
		if _ra7e198a3fRunLoop(1, func() {
			__ractx._ra7e198a3fLoop8()
		}) {
			return
		}
	}
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fStep10() {
	__ractx.v7 = openAIChatBody{Model: __ractx.v0.Model,
		Messages: __ractx.v5, MaxTokens: __ractx.v0.MaxTokens, Temperature: __ractx.v0.Temperature}
}
func (__ractx *_ra7e198a3fCtx) _ra7e198a3fRangeValue12() {
	__ractx.t14 = __ractx.v0.Tools
}
