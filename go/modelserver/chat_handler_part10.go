package modelserver

import (
	"context"
	"errors"
	"reassay/telemetry"
	"strconv"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

func _raa616f02bRecoverLoop(id int, value any) bool {
	if value == nil {
		return false
	}
	signal, ok := value.(_raa616f02bLoop)
	if !_raa616f02bLoopMatches(signal, ok, id) {
		panic(value)
	}
	return signal.breakLoop
}
func _raa616f02bLoopMatches(signal _raa616f02bLoop, ok bool, id int) bool {
	return ok && signal.id == id
}
func _raa616f02bAll(fns ...func() bool) bool {
	for _, fn := range fns {
		if !fn() {
			return false
		}
	}
	return true
}
func _raa616f02bAny(fns ...func() bool) bool {
	for _, fn := range fns {
		if fn() {
			return true
		}
	}
	return false
}
func (s *Server) chatSpan(ctx context.Context, req ChatRequest) (context.Context, trace.Span) {
	attrs := []attribute.KeyValue{attribute.String("gen_ai.provider.name",
		req.Provider), attribute.String("gen_ai.request.model",
		req.Model), attribute.String("gen_ai.request.stream", strconv.FormatBool(req.Stream))}
	if req.Configuration != nil {
		attrs = append(attrs, attribute.String("reassay.configuration_id", req.Configuration.ID))
	}
	if sessionID := telemetry.SessionID(ctx); sessionID != "" {
		attrs = append(attrs, attribute.String("session.id", sessionID), attribute.String("langfuse.session.id", sessionID))
	}
	return telemetry.From(ctx).Start(ctx, "model.chat", trace.SpanKindServer, attrs...)
}
func (s *Server) failChat(span trace.Span, pending *flight, id string, err error) {
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
	s.flights.finish(receiptKey("", id), pending, nil, err)
}
func setChatResponseAttributes(span trace.Span, response *ChatResponse) {
	span.SetAttributes(attribute.String("gen_ai.response.model",
		response.Model), attribute.Int("gen_ai.usage.input_tokens",
		response.Usage.Input), attribute.Int("gen_ai.usage.output_tokens",
		response.Usage.Output), attribute.Int("gen_ai.usage.reasoning.output_tokens", response.Usage.Reasoning))
}
func chatFailure(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return wrapFail(errTimeout, err, "upstream request timed out")
	}
	return wrapFail(errUpstream, err, err.Error())
}
