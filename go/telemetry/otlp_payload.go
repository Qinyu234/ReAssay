package telemetry

import (
	"sort"
	"strconv"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func buildOTLPPayload(spans []sdktrace.ReadOnlySpan) otlpPayload {
	converted := make([]otlpSpan, 0, len(spans))
	for _, span := range spans {
		converted = append(converted, buildOTLPSpan(span))
	}
	return otlpPayload{ResourceSpans: []otlpResourceSpans{{
		Resource: otlpResource{Attributes: []otlpAttribute{{
			Key: "service.name", Value: stringValue("reassay"),
		}}},
		ScopeSpans: []otlpScopeSpans{{
			Scope: otlpScope{Name: tracerName}, Spans: converted,
		}},
	}}}
}

func buildOTLPSpan(span sdktrace.ReadOnlySpan) otlpSpan {
	sc := span.SpanContext()
	values := make(map[string]otlpValue, len(span.Attributes())+8)
	for _, attr := range span.Attributes() {
		values[string(attr.Key)] = otlpValueFromAttribute(attr.Value)
	}
	existing := attributeMap(span.Attributes())
	for key, value := range langfuseAttributes(span.Name(), existing) {
		values[key] = stringValue(value)
	}
	keys := make([]string, 0, len(values))
	for key := range values {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	attrs := make([]otlpAttribute, 0, len(keys))
	for _, key := range keys {
		attrs = append(attrs, otlpAttribute{Key: key, Value: values[key]})
	}
	record := otlpSpan{
		TraceID: sc.TraceID().String(), SpanID: sc.SpanID().String(), Name: span.Name(),
		Kind:              spanKindText(span.SpanKind()),
		StartTimeUnixNano: strconv.FormatInt(span.StartTime().UnixNano(), 10),
		EndTimeUnixNano:   strconv.FormatInt(span.EndTime().UnixNano(), 10),
		Attributes:        attrs, Status: otlpStatus{Code: StatusCode(span.Status().Code)},
		Events: otlpEvents(span.Events()),
	}
	if parent := span.Parent(); parent.IsValid() {
		record.ParentSpanID = parent.SpanID().String()
	}
	return record
}
