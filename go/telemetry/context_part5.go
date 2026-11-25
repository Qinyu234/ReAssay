package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/trace"
)

func _raa098c908LoopMatches(signal _raa098c908Loop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa098c908All(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa098c908Any(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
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
