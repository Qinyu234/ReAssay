package telemetry

import (
	"context"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

func (r *Recorder) Start(ctx context.Context, name string, kind trace.SpanKind, attrs ...attribute.KeyValue) (context.Context, trace.Span) {
	if ctx == nil {
		ctx = context.Background()
	}
	recorder := r
	if recorder == nil {
		recorder = noopRecorder
	}
	ctx = context.WithValue(ctx, recorderKey{}, recorder)
	tracer := recorder.tracer
	if tracer == nil {
		tracer = noopRecorder.tracer
	}
	return tracer.Start(ctx, name, trace.WithSpanKind(kind), trace.WithAttributes(attrs...))
}

func (r *Recorder) Middleware(component string, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		ctx := traceContextPropagator.Extract(req.Context(), propagation.HeaderCarrier(req.Header))
		attrs := []attribute.KeyValue{
			attribute.String("http.request.method", req.Method),
			attribute.String("url.path", req.URL.Path),
			attribute.String("reassay.component", component),
		}
		if sessionID := strings.TrimSpace(req.Header.Get("X-ReAssay-Session")); sessionID != "" {
			attrs = append(attrs,
				attribute.String("session.id", sessionID),
				attribute.String("langfuse.session.id", sessionID),
			)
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
	if header == nil || ctx == nil {
		return
	}
	if !trace.SpanContextFromContext(ctx).IsValid() {
		return
	}
	traceContextPropagator.Inject(ctx, propagation.HeaderCarrier(header))
}

func From(ctx context.Context) *Recorder {
	if ctx != nil {
		if recorder, ok := ctx.Value(recorderKey{}).(*Recorder); ok && recorder != nil {
			return recorder
		}
	}
	return noopRecorder
}

func TraceIDs(ctx context.Context) (traceID, spanID string) {
	if ctx == nil {
		return "", ""
	}
	sc := trace.SpanContextFromContext(ctx)
	if !sc.IsValid() {
		return "", ""
	}
	return sc.TraceID().String(), sc.SpanID().String()
}
