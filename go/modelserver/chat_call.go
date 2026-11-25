package modelserver

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func (s *Server) runStreamChat(w http.ResponseWriter,
	ctx context.Context, span trace.Span, req ChatRequest, digest string, pending *flight) {
	__ractx := &_ra7bf073a2Ctx{v0: s, v1: w, v2: ctx, v3: span, v4: req, v5: digest, v6: pending}
	defer func() {
		value := recover()
		_ra7bf073a2RecoverReturn(value)
	}()
	defer func() {
		_ra7bf073a2RunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra7bf073a2Ctx struct {
	v0     *Server
	v1     http.ResponseWriter
	v2     context.Context
	v3     trace.Span
	v4     ChatRequest
	v5     string
	v6     *flight
	v7     http.Flusher
	v8     *ChatResponse
	v9     []string
	v10    error
	defers []func()
}

func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Step1() {
	writeStreamHeader(__ractx.v1)
	__ractx.v7, _ = __ractx.v1.(http.Flusher)
	__ractx.v8, __ractx.v9, __ractx.v10 = __ractx.v0.call(__ractx.v2, __ractx.v4, func(delta string) {
		writeEvent(__ractx.v1, map[string]any{"delta": delta})
		if __ractx.v7 != nil {
			__ractx.v7.Flush()
		}
	})
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Cond3() bool {
	return __ractx.v10 != nil
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Step5() {
	__ractx.v0.failChat(__ractx.v3, __ractx.v6, __ractx.v4.ID, __ractx.v10)
	writeEvent(__ractx.v1, map[string]any{"error": __ractx.v10.Error()})
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Cond7() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Step9() {
	__ractx.v7.Flush()
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Then8() {
	__ractx._ra7bf073a2Step9()
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2If6() {
	if __ractx._ra7bf073a2Cond7() {
		__ractx._ra7bf073a2Then8()
	}
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Then4() {
	__ractx._ra7bf073a2Step5()
	__ractx._ra7bf073a2If6()
	{
		panic(_ra7bf073a2Return)
	}
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2If2() {
	if __ractx._ra7bf073a2Cond3() {
		__ractx._ra7bf073a2Then4()
	}
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Step10() {
	__ractx.v3.SetStatus(codes.Ok, "")
	setChatResponseAttributes(__ractx.v3, __ractx.v8)
	__ractx.v0.publish(__ractx.v4, __ractx.v5, __ractx.v8, __ractx.v9, __ractx.v6)
	writeEvent(__ractx.v1, map[string]any{"done": true, "response": __ractx.v8})
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Cond12() bool {
	return __ractx.v7 != nil
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Step14() {
	__ractx.v7.Flush()
}
func (__ractx *_ra7bf073a2Ctx) _ra7bf073a2Then13() {
	__ractx._ra7bf073a2Step14()
}
