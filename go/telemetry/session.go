package telemetry

import (
	"context"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func SessionID(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	span, ok := trace.SpanFromContext(ctx).(sdktrace.ReadOnlySpan)
	if !ok {
		return ""
	}
	for _, attr := range span.Attributes() {
		if attr.Key == attribute.Key("session.id") {
			if value := attributeText(attr.Value); value != "" {
				return value
			}
		}
	}
	return ""
}

func StatusCode(code codes.Code) string {
	switch code {
	case codes.Ok:
		return "STATUS_CODE_OK"
	case codes.Error:
		return "STATUS_CODE_ERROR"
	default:
		return "STATUS_CODE_UNSET"
	}
}
