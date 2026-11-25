package modelserver

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"reassay/localtoken"
	"reassay/telemetry"
)

func (s *Server) handleChat(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, "/v1/chat accepts POST only")
		return
	}
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "Authorization: Bearer <token> is required")
		return
	}
	var req ChatRequest
	if err := decodeJSON(r, &req); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := validateChatIdentity(&req); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := s.bindChat(&req); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := validateChatRequest(&req); err != nil {
		writeServiceError(w, err)
		return
	}
	if err := s.bindEndpoint(&req); err != nil {
		writeServiceError(w, err)
		return
	}
	s.serveChat(w, r, req)
}

func validateChatIdentity(req *ChatRequest) error {
	if req.ID == "" {
		return fail(errInvalid, "id is required as the idempotency key")
	}
	if req.ContextDigest != "" && !validContextDigest(req.ContextDigest) {
		return fail(errInvalid, "context_digest must be 64 lowercase hexadecimal characters")
	}
	return nil
}

func validateChatRequest(req *ChatRequest) error {
	if req.Provider == "" || req.Model == "" {
		return fail(errInvalid, "provider and model are required")
	}
	if len(req.Messages) == 0 && req.System == "" {
		return fail(errInvalid, "messages or system are required")
	}
	return nil
}

func (s *Server) bindEndpoint(req *ChatRequest) error {
	client, endpoint, err := s.endpoints.bind(req.Provider)
	if err != nil {
		return err
	}
	req.client, req.endpoint = client, endpoint
	return nil
}

func (s *Server) serveChat(w http.ResponseWriter, r *http.Request, req ChatRequest) {
	digest := requestDigest(req)
	outcome, err := s.begin("", req.ID, digest)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	if outcome.replay != nil {
		response := outcome.replay.Response
		response.Replayed = true
		s.emit(w, req, response, outcome.replay.Deltas)
		return
	}
	if !outcome.leader {
		receipt, err := waitFlight(r.Context(), outcome.pending)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		response := receipt.Response
		response.Replayed = true
		s.emit(w, req, response, receipt.Deltas)
		return
	}
	s.runChat(w, r, req, digest, outcome.pending)
}

func (s *Server) runChat(w http.ResponseWriter, r *http.Request, req ChatRequest, digest string, pending *flight) {
	ctx, span := s.chatSpan(r.Context(), req)
	defer span.End()
	if req.TimeoutMs > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, time.Duration(req.TimeoutMs)*time.Millisecond)
		defer cancel()
	}
	if req.Stream {
		s.runStreamChat(w, ctx, span, req, digest, pending)
		return
	}
	response, deltas, err := s.call(ctx, req, nil)
	if err != nil {
		s.failChat(span, pending, req.ID, err)
		writeServiceError(w, err)
		return
	}
	span.SetStatus(codes.Ok, "")
	setChatResponseAttributes(span, response)
	s.publish(req, digest, response, deltas, pending)
	writeJSON(w, http.StatusOK, response)
}

func (s *Server) chatSpan(ctx context.Context, req ChatRequest) (context.Context, trace.Span) {
	attrs := []attribute.KeyValue{
		attribute.String("gen_ai.provider.name", req.Provider),
		attribute.String("gen_ai.request.model", req.Model),
		attribute.String("gen_ai.request.stream", strconv.FormatBool(req.Stream)),
	}
	if req.Configuration != nil {
		attrs = append(attrs, attribute.String("reassay.configuration_id", req.Configuration.ID))
	}
	if sessionID := telemetry.SessionID(ctx); sessionID != "" {
		attrs = append(attrs,
			attribute.String("session.id", sessionID),
			attribute.String("langfuse.session.id", sessionID),
		)
	}
	return telemetry.From(ctx).Start(ctx, "model.chat", trace.SpanKindServer, attrs...)
}

func (s *Server) failChat(span trace.Span, pending *flight, id string, err error) {
	span.RecordError(err)
	span.SetStatus(codes.Error, err.Error())
	s.flights.finish(receiptKey("", id), pending, nil, err)
}

func setChatResponseAttributes(span trace.Span, response *ChatResponse) {
	span.SetAttributes(
		attribute.String("gen_ai.response.model", response.Model),
		attribute.Int("gen_ai.usage.input_tokens", response.Usage.Input),
		attribute.Int("gen_ai.usage.output_tokens", response.Usage.Output),
		attribute.Int("gen_ai.usage.reasoning.output_tokens", response.Usage.Reasoning),
	)
}

func chatFailure(err error) error {
	if errors.Is(err, context.DeadlineExceeded) {
		return wrapFail(errTimeout, err, "upstream request timed out")
	}
	return wrapFail(errUpstream, err, err.Error())
}
