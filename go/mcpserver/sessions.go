package mcpserver

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"

	"reassay/localtoken"
	"reassay/store"
	"reassay/telemetry"
)

type sessionSummary struct {
	ID        string `json:"id"`
	Project   string `json:"project"`
	Cwd       string `json:"cwd"`
	Provider  string `json:"provider"`
	Model     string `json:"model"`
	CreatedAt int64  `json:"created_at"`
	Events    int    `json:"events"`
}

type sessionView struct {
	ID        string        `json:"id"`
	Project   string        `json:"project"`
	Cwd       string        `json:"cwd"`
	Provider  string        `json:"provider"`
	Model     string        `json:"model"`
	CreatedAt int64         `json:"created_at"`
	Events    []store.Event `json:"events"`
}

type createSessionRequest struct {
	Cwd      string `json:"cwd"`
	Provider string `json:"provider"`
	Model    string `json:"model"`
}

func (s *Server) requireToken(w http.ResponseWriter, r *http.Request) bool {
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "要带 Authorization: Bearer <token>；令牌在 .reassay/token")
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

func (s *Server) handleSessionsList(w http.ResponseWriter, r *http.Request) {
	if !s.requireToken(w, r) {
		return
	}
	sessions, err := s.store.List()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	out := make([]sessionSummary, 0, len(sessions))
	for _, session := range sessions {
		out = append(out, summarizeSession(session))
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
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

func (s *Server) handleSessionsCreate(w http.ResponseWriter, r *http.Request) {
	if !s.requireToken(w, r) {
		return
	}
	_, span := s.startSession(r.Context(), "new", "", "", "")
	defer span.End()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "读请求体失败")
		writeError(w, http.StatusBadRequest, "读请求体失败："+err.Error())
		return
	}
	var req createSessionRequest
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "请求体不是合法 JSON")
			writeError(w, http.StatusBadRequest, "请求体不是合法 JSON："+err.Error())
			return
		}
	}
	cwd := strings.TrimSpace(req.Cwd)
	if cwd == "" {
		cwd = s.world.Root()
	}
	provider := firstNonEmpty(strings.TrimSpace(req.Provider), s.modelProvider)
	model := firstNonEmpty(strings.TrimSpace(req.Model), s.modelModel)
	if strings.TrimSpace(provider) == "" || strings.TrimSpace(model) == "" {
		span.SetStatus(codes.Error, "缺 provider/model")
		writeError(w, http.StatusBadRequest, "缺 provider/model：请求里给，或启动 mcpserver 时用 -provider / -model-name 给默认值")
		return
	}
	span.SetAttributes(sessionAttributes("", provider, model)...)
	session, err := s.store.Create(cwd, provider, model)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "建会话失败")
		writeError(w, http.StatusInternalServerError, "建会话失败："+err.Error())
		return
	}
	span.SetAttributes(sessionAttributes(session.Header.ID, "", "")...)
	span.SetStatus(codes.Ok, "")
	writeJSON(w, http.StatusCreated, viewSession(session))
}

func (s *Server) handleSessionGet(w http.ResponseWriter, r *http.Request) {
	if !s.requireToken(w, r) {
		return
	}
	id := r.PathValue("id")
	session, err := s.store.Load(id)
	if err != nil {
		writeError(w, http.StatusNotFound, "没有这个会话："+id)
		return
	}
	writeJSON(w, http.StatusOK, viewSession(session))
}

func (s *Server) handleSessionAppend(w http.ResponseWriter, r *http.Request) {
	if !s.requireToken(w, r) {
		return
	}
	id := r.PathValue("id")
	ctx, span := s.startSession(r.Context(), "append", id, "", "")
	defer span.End()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "读请求体失败")
		writeError(w, http.StatusBadRequest, "读请求体失败："+err.Error())
		return
	}
	var event store.Event
	if err := json.Unmarshal(body, &event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "请求体不是合法 JSON")
		writeError(w, http.StatusBadRequest, "请求体不是合法 JSON："+err.Error())
		return
	}
	if event.Seq != 0 {
		span.SetStatus(codes.Error, "seq 由服务端分配")
		writeError(w, http.StatusBadRequest, "seq 由服务端分配，请求里必须是 0")
		return
	}
	if event.Type == "kill" {
		span.SetStatus(codes.Error, "kill 不能走 append")
		writeError(w, http.StatusBadRequest, "kill 只能走 /v1/sessions/{id}/kill")
		return
	}
	session, err := s.store.Load(id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "没有这个会话")
		writeError(w, http.StatusNotFound, "没有这个会话："+id)
		return
	}
	span.SetAttributes(sessionAttributes(session.ID(), session.Header.Provider, session.Header.Model)...)
	event.Time = s.now().UnixMilli()
	event.TraceID, event.SpanID = telemetry.TraceIDs(ctx)
	if err := session.Append(event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "事件没写进会话")
		if errors.Is(err, store.ErrKilled) {
			writeError(w, http.StatusConflict, "会话已经终止")
			return
		}
		writeError(w, http.StatusInternalServerError, "事件没写进会话："+err.Error())
		return
	}
	span.SetStatus(codes.Ok, "")
	writeJSON(w, http.StatusOK, session.Events[len(session.Events)-1])
}

func (s *Server) handleSessionKill(w http.ResponseWriter, r *http.Request) {
	if !s.requireToken(w, r) {
		return
	}
	id := r.PathValue("id")
	_, span := s.startSession(r.Context(), "kill", id, "", "")
	defer span.End()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "读请求体失败")
		writeError(w, http.StatusBadRequest, "读请求体失败："+err.Error())
		return
	}
	var req struct {
		Reason string `json:"reason"`
	}
	if len(strings.TrimSpace(string(body))) > 0 {
		if err := json.Unmarshal(body, &req); err != nil {
			span.RecordError(err)
			span.SetStatus(codes.Error, "请求体不是合法 JSON")
			writeError(w, http.StatusBadRequest, "请求体不是合法 JSON："+err.Error())
			return
		}
	}
	session, err := s.store.Load(id)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "没有这个会话")
		writeError(w, http.StatusNotFound, "没有这个会话："+id)
		return
	}
	span.SetAttributes(sessionAttributes(session.ID(), session.Header.Provider, session.Header.Model)...)
	if err := session.Kill(req.Reason); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "终止没写进会话")
		if errors.Is(err, store.ErrKilled) {
			writeError(w, http.StatusConflict, "会话已经终止")
			return
		}
		writeError(w, http.StatusInternalServerError, "终止没写进会话："+err.Error())
		return
	}
	span.SetStatus(codes.Ok, "")
	writeJSON(w, http.StatusOK, map[string]any{
		"session": session.ID(), "killed": true, "reason": req.Reason,
	})
}
