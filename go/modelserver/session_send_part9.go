package modelserver

import (
	"context"
	"time"
)

func _ra8f53ae00RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra8f53ae00Loop)
	if !_ra8f53ae00LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra8f53ae00LoopMatches(signal _ra8f53ae00Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra8f53ae00All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra8f53ae00Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) replaySession(id, requestID string, receipt *Receipt) (*ChatResponse, error) {
	if err := appendAssistantOnce(s.sessions, id, requestID, receipt.Response); err != nil {
		return nil, storeError(err)
	}
	response := receipt.Response
	response.Replayed = true
	return &response, nil
}
func (s *Server) runSessionChat(ctx context.Context, id string,
	chat ChatRequest, digest string, pending *flight) (result1 *ChatResponse, result2 error) {
	__ractx := &_ra8cb80cddCtx{v0: s, v1: ctx, v2: id, v3: chat, v4: digest, v5: pending}
	defer func() {
		value := recover()
		result1 = __ractx.t6
		result2 = __ractx.t7
		_ra8cb80cddRecoverReturn(value)
	}()
	defer func() {
		_ra8cb80cddRunDefers(__ractx.defers)
	}()
	__ractx.execute()
	return
}

type _ra8cb80cddCtx struct {
	v0     *Server
	v1     context.Context
	v2     string
	v3     ChatRequest
	v4     string
	v5     *flight
	t6     *ChatResponse
	t7     error
	v8     context.CancelFunc
	v9     *ChatResponse
	v10    []string
	v11    error
	v12    error
	defers []func()
}

func (__ractx *_ra8cb80cddCtx) _ra8cb80cddCond2() bool {
	return __ractx.v3.TimeoutMs > 0
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddStep4() {
	__ractx.v1, __ractx.v8 = context.WithTimeout(__ractx.v1, time.Duration(__ractx.v3.TimeoutMs)*time.Millisecond)
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddThen3() {
	{
		__ractx.v8 = *new(context.CancelFunc)
	}
	__ractx._ra8cb80cddStep4()
	{
		deferFn := __ractx.v8
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddIf1() {
	if __ractx._ra8cb80cddCond2() {
		__ractx._ra8cb80cddThen3()
	}
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddStep5() {
	__ractx.v9, __ractx.v10, __ractx.v11 = __ractx.v0.call(__ractx.v1, __ractx.v3, nil)
}
func (__ractx *_ra8cb80cddCtx) _ra8cb80cddCond7() bool {
	return __ractx.v11 != nil
}
