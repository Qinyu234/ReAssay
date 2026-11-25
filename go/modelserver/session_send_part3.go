package modelserver

import "reassay/store"

func _ra2bc7cd68RecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _ra2bc7cd68Return {
		panic(value)
	}
}
func _ra2bc7cd68RunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _ra2bc7cd68RecoverLoop(id, recover())
	}()
	fn()
	return
}
func _ra2bc7cd68RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra2bc7cd68Loop)
	if !_ra2bc7cd68LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra2bc7cd68LoopMatches(signal _ra2bc7cd68Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra2bc7cd68All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra2bc7cd68Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) prepareSessionChat(id string, session *store.Session,
	req SendSessionRequest) (result1 ChatRequest, result2 string, result3 error) {
	__ractx := &_ra96908a7cCtx{v0: s, v1: id, v2: session, v3: req}
	defer func() {
		value := recover()
		result1 = __ractx.t4
		result2 = __ractx.t5
		result3 = __ractx.t6
		_ra96908a7cRecoverReturn(value)
	}()
	defer func() {
		_ra96908a7cRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra96908a7cCtx struct {
	v0     *Server
	v1     string
	v2     *store.Session
	v3     SendSessionRequest
	t4     ChatRequest
	t5     string
	t6     error
	v7     ChatRequest
	v8     error
	v9     error
	v10    string
	v11    error
	defers []func()
}

func (__ractx *_ra96908a7cCtx) _ra96908a7cStep1() {
	__ractx.v7 = ChatRequest{ID: __ractx.v3.ID,
		Provider: __ractx.v2.Header.Provider, Model: __ractx.v2.Header.Model,
		System: __ractx.v3.System, Messages: sessionMessages(__ractx.v2),
		Tools: sortedTools(__ractx.v3.Tools), MaxTokens: __ractx.v3.MaxTokens,
		Temperature: __ractx.v3.Temperature, Stream: __ractx.v3.Stream,
		TimeoutMs: __ractx.v3.TimeoutMs, Configuration: __ractx.v3.Configuration, sessionID: __ractx.v1}
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cCond3() bool {
	return __ractx.v8 != nil
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cIfInit4() {
	__ractx.v8 = __ractx.v0.bindChat(&__ractx.v7)
}
func (__ractx *_ra96908a7cCtx) _ra96908a7cThen5() {
	{
		__ractx.t4, __ractx.t5, __ractx.t6 = ChatRequest{}, "", __ractx.v8
		panic(_ra96908a7cReturn)
	}
}
