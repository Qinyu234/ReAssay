package mcpserver

import (
	"context"
	"net/http"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"reassay/localtoken"
	"reassay/store"
	"reassay/telemetry"
)

func (s *Server) requireToken(w http.ResponseWriter, r *http.Request) bool {
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "Authorization: Bearer <token> is required; the token is in .reassay/token")
		return false
	}
	return true
}

func summarizeSession(session *store.Session) sessionSummary {
	return sessionSummary{
		ID: session.Header.ID, Project: session.Header.Project, Cwd: session.Header.Cwd,
		Provider: session.Header.Provider, Model: session.Header.Model,
		CreatedAt: session.Header.CreatedAt, Events: len(session.Events),
	}
}

func viewSession(session *store.Session) sessionView {
	events := session.Events
	if events == nil {
		events = []store.Event{}
	}
	return sessionView{
		ID: session.Header.ID, Project: session.Header.Project, Cwd: session.Header.Cwd,
		Provider: session.Header.Provider, Model: session.Header.Model,
		CreatedAt: session.Header.CreatedAt, Events: events,
	}
}

func (s *Server) startSession(ctx context.Context, operation, id, provider, model string) (context.Context, trace.Span) {
	attrs := []attribute.KeyValue{attribute.String("session.operation", operation)}
	if id != "" {
		attrs = append(attrs, attribute.String("session.id", id))
	}
	if provider != "" {
		attrs = append(attrs, attribute.String("gen_ai.provider.name", provider))
	}
	if model != "" {
		attrs = append(attrs, attribute.String("gen_ai.request.model", model))
	}
	return telemetry.From(ctx).Start(ctx, "session.send", trace.SpanKindServer, attrs...)
}

func sessionAttributes(id, provider, model string) []attribute.KeyValue {
	attrs := make([]attribute.KeyValue, 0, 3)
	if id != "" {
		attrs = append(attrs, attribute.String("session.id", id))
	}
	if provider != "" {
		attrs = append(attrs, attribute.String("gen_ai.provider.name", provider))
	}
	if model != "" {
		attrs = append(attrs, attribute.String("gen_ai.request.model", model))
	}
	return attrs
}
