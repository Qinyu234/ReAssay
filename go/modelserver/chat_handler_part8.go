package modelserver

import (
	"context"
	"net/http"
	"time"

	"go.opentelemetry.io/otel/trace"
)

func _ra44162079RecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_ra44162079Loop)
	if !_ra44162079LoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _ra44162079LoopMatches(signal _ra44162079Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _ra44162079All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _ra44162079Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) runChat(w http.ResponseWriter, r *http.Request, req ChatRequest, digest string, pending *flight) {
	__ractx := &_raa616f02bCtx{v0: s, v1: w, v2: r, v3: req, v4: digest, v5: pending}
	defer func() {
		value := recover()
		_raa616f02bRecoverReturn(value)
	}()
	defer func() {
		_raa616f02bRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _raa616f02bCtx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     *http.Request
	v3     ChatRequest
	v4     string
	v5     *flight
	v6     context.Context
	v7     trace.Span
	v8     context.CancelFunc
	v9     *ChatResponse
	v10    []string
	v11    error
	defers []func()
}

func (__ractx *_raa616f02bCtx) _raa616f02bStep1() {
	__ractx.v6, __ractx.v7 = __ractx.v0.chatSpan(__ractx.v2.Context(), __ractx.v3)
}
func (__ractx *_raa616f02bCtx) _raa616f02bCond3() bool {
	return __ractx.v3.TimeoutMs > 0
}
func (__ractx *_raa616f02bCtx) _raa616f02bStep5() {
	__ractx.v6, __ractx.v8 = context.WithTimeout(__ractx.v6, time.Duration(__ractx.v3.TimeoutMs)*time.Millisecond)
}
func (__ractx *_raa616f02bCtx) _raa616f02bThen4() {
	{
		__ractx.v8 = *new(context.CancelFunc)
	}
	__ractx._raa616f02bStep5()
	{
		deferFn := __ractx.v8
		__ractx.defers = append(__ractx.defers, func() {
			deferFn()
		})
	}
}
func (__ractx *_raa616f02bCtx) _raa616f02bIf2() {
	if __ractx._raa616f02bCond3() {
		__ractx._raa616f02bThen4()
	}
}
func (__ractx *_raa616f02bCtx) _raa616f02bCond7() bool {
	return __ractx.v3.Stream
}
func (__ractx *_raa616f02bCtx) _raa616f02bStep9() {
	__ractx.v0.runStreamChat(__ractx.v1, __ractx.v6, __ractx.v7, __ractx.v3, __ractx.v4, __ractx.v5)
}
func (__ractx *_raa616f02bCtx) _raa616f02bThen8() {
	__ractx._raa616f02bStep9()
	{
		panic(_raa616f02bReturn)
	}
}
