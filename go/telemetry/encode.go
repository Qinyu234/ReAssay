package telemetry

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func encodeSpan(span sdktrace.ReadOnlySpan) ([]byte, error) {
	sc := span.SpanContext()
	record := spanRecord{
		TraceID: sc.TraceID().String(), SpanID: sc.SpanID().String(), Name: span.Name(),
		Kind:              spanKindText(span.SpanKind()),
		StartTimeUnixNano: strconv.FormatInt(span.StartTime().UnixNano(), 10),
		EndTimeUnixNano:   strconv.FormatInt(span.EndTime().UnixNano(), 10),
		Attributes:        attributeMap(span.Attributes()),
		Status:            spanStatus{Code: StatusCode(span.Status().Code)},
		Events:            eventRecords(span.Events()),
	}
	if parent := span.Parent(); parent.IsValid() {
		record.ParentSpanID = parent.SpanID().String()
	}
	line, err := json.Marshal(record)
	if err != nil {
		return nil, fmt.Errorf("telemetry: encode trace: %w", err)
	}
	return append(line, '\n'), nil
}

func attributeMap(attrs []attribute.KeyValue) map[string]string {
	if len(attrs) == 0 {
		return nil
	}
	out := make(map[string]string, len(attrs))
	for _, attr := range attrs {
		out[string(attr.Key)] = attributeText(attr.Value)
	}
	return out
}

func attributeText(value attribute.Value) string {
	switch value.Type() {
	case attribute.STRING:
		return value.AsString()
	case attribute.INT64:
		return strconv.FormatInt(value.AsInt64(), 10)
	case attribute.FLOAT64:
		return strconv.FormatFloat(value.AsFloat64(), 'g', -1, 64)
	case attribute.BOOL:
		return strconv.FormatBool(value.AsBool())
	case attribute.STRINGSLICE:
		return strings.Join(value.AsStringSlice(), ",")
	default:
		return fmt.Sprint(value.AsInterface())
	}
}
