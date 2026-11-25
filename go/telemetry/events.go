package telemetry

import (
	"fmt"
	"strconv"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

func eventRecords(events []sdktrace.Event) []spanEvent {
	if len(events) == 0 {
		return nil
	}
	out := make([]spanEvent, 0, len(events))
	for _, event := range events {
		out = append(out, spanEvent{
			Name: event.Name, TimeUnixNano: strconv.FormatInt(event.Time.UnixNano(), 10),
		})
	}
	return out
}

func spanKindText(kind trace.SpanKind) string {
	switch kind {
	case trace.SpanKindServer:
		return "SPAN_KIND_SERVER"
	case trace.SpanKindClient:
		return "SPAN_KIND_CLIENT"
	case trace.SpanKindProducer:
		return "SPAN_KIND_PRODUCER"
	case trace.SpanKindConsumer:
		return "SPAN_KIND_CONSUMER"
	case trace.SpanKindInternal:
		return "SPAN_KIND_INTERNAL"
	default:
		return "SPAN_KIND_UNSPECIFIED"
	}
}

func formatTraceparent(sc trace.SpanContext) string {
	flags := "00"
	if sc.IsSampled() {
		flags = "01"
	}
	return fmt.Sprintf("00-%s-%s-%s", sc.TraceID().String(), sc.SpanID().String(), flags)
}
