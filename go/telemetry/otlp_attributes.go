package telemetry

import (
	"strconv"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

func otlpEvents(events []sdktrace.Event) []otlpEvent {
	if len(events) == 0 {
		return nil
	}
	out := make([]otlpEvent, 0, len(events))
	for _, event := range events {
		out = append(out, otlpEvent{
			Name: event.Name, TimeUnixNano: strconv.FormatInt(event.Time.UnixNano(), 10),
		})
	}
	return out
}

func otlpValueFromAttribute(value attribute.Value) otlpValue {
	switch value.Type() {
	case attribute.BOOL:
		converted := value.AsBool()
		return otlpValue{BoolValue: &converted}
	case attribute.INT64:
		converted := strconv.FormatInt(value.AsInt64(), 10)
		return otlpValue{IntValue: &converted}
	case attribute.FLOAT64:
		converted := value.AsFloat64()
		return otlpValue{DoubleValue: &converted}
	case attribute.STRINGSLICE:
		converted := strings.Join(value.AsStringSlice(), ",")
		return otlpValue{StringValue: &converted}
	default:
		converted := attributeText(value)
		return otlpValue{StringValue: &converted}
	}
}

func stringValue(value string) otlpValue {
	converted := value
	return otlpValue{StringValue: &converted}
}
