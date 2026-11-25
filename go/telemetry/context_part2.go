package telemetry

import (
	"context"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

type _rab4f0d60dLoop struct {
	id        int
	breakLoop bool
}

func _rab4f0d60dRunDefers(defers []func()) {
	for index := len(defers) - 1; index >= 0; index-- {
		defers[index]()
	}
}
func _rab4f0d60dRecoverReturn(value any) {
	if value == nil {
		return
	}
	if value != _rab4f0d60dReturn {
		panic(value)
	}
}
func _rab4f0d60dRunLoop(id int, fn func()) (broke bool) {
	defer func() {
		broke = _rab4f0d60dRecoverLoop(id, recover())
	}()
	fn()
	return
}
func _rab4f0d60dRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_rab4f0d60dLoop)
	if !_rab4f0d60dLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _rab4f0d60dLoopMatches(signal _rab4f0d60dLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _rab4f0d60dAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _rab4f0d60dAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (r *Recorder) Middleware(component string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ctx := traceContextPropagator.Extract(req.Context(), propagation.HeaderCarrier(req.Header))
		attrs := []attribute.KeyValue{attribute.String("http.request.method",
			req.Method), attribute.String("url.path", req.URL.Path), attribute.String("reassay.component", component)}
		if sessionID := strings.TrimSpace(req.Header.Get("X-ReAssay-Session")); sessionID != "" {
			attrs = append(attrs, attribute.String("session.id", sessionID), attribute.String("langfuse.session.id", sessionID))
		}
		ctx, span := r.Start(ctx, component+".http", trace.SpanKindServer, attrs...)
		defer span.End()
		sc := span.SpanContext()
		if sc.IsValid() {
			w.Header().Set("traceparent", formatTraceparent(sc))
			if state := sc.TraceState().String(); state != "" {
				w.Header().Set("tracestate", state)
			}
		}
		next.ServeHTTP(w, req.WithContext(ctx))
	})
}
func (r *Recorder) Inject(ctx context.Context, header http.Header) {
	__ractx := &_ra170598eaCtx{v0: r, v1: ctx, v2: header}
	defer func() {
		value := recover()
		_ra170598eaRecoverReturn(value)
	}()
	defer func() {
		_ra170598eaRunDefers(__ractx.defers)
	}()
	__ractx.execute()
}

type _ra170598eaCtx struct {
	v0     *Recorder
	v1     context.Context
	v2     http.Header
	defers []func()
}
