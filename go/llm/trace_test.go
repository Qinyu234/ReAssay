package llm

import (
	"context"
	"strings"
	"testing"

	"go.opentelemetry.io/otel/trace"

	"reassay/telemetry"
)

func TestCallInjectsTraceparent(t *testing.T) {
	srv, captured := fake(t, `{"model":"m","choices":[{"message":{"role":"assistant","content":"ok"}}]}`)
	recorder, err := telemetry.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open trace: %v", err)
	}
	defer recorder.Close()

	ctx, span := recorder.Start(context.Background(), "llm.test", trace.SpanKindClient)
	defer span.End()
	traceID, spanID := telemetry.TraceIDs(ctx)

	_, err = Call(ctx, &Client{
		HTTP: srv.Client(),
		Key:  func(string) (string, error) { return "k", nil },
	}, Request{
		Provider: srv.URL,
		Model:    "m",
		Messages: []Message{{Role: "user", Text: "hello"}},
	})
	if err != nil {
		t.Fatalf("Call: %v", err)
	}

	parts := strings.Split(captured.header.Get("traceparent"), "-")
	if len(parts) != 4 {
		t.Fatalf("upstream traceparent = %q", captured.header.Get("traceparent"))
	}
	if parts[1] != traceID || parts[2] != spanID {
		t.Errorf("upstream traceparent = %q, want trace=%s span=%s", captured.header.Get("traceparent"), traceID, spanID)
	}
}
