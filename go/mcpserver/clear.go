package mcpserver

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"

	"go.opentelemetry.io/otel/codes"

	"reassay/localtoken"
	"reassay/store"
)

type clearRequest struct {
	Reason string `json:"reason,omitempty"`
}

type clearResponse struct {
	ID      string `json:"id"`
	Cleared bool   `json:"cleared"`
	Killed  bool   `json:"killed"`
	Already bool   `json:"already"`
}

func (s *Server) handleSessionClear(w http.ResponseWriter, r *http.Request) {
	if !localtoken.Check(r, s.token) {
		writeError(w, http.StatusUnauthorized, "要带 Authorization: Bearer <token>；令牌在 .reassay/token")
		return
	}
	id := r.PathValue("id")
	_, span := s.startSession(r.Context(), "clear", id, "", "")
	defer span.End()
	body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, "读请求体失败")
		writeError(w, http.StatusBadRequest, "读请求体失败："+err.Error())
		return
	}
	var req clearRequest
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
	if session.Killed() {
		span.SetStatus(codes.Ok, "")
		writeJSON(w, http.StatusOK, clearResponse{ID: session.ID(), Cleared: true, Killed: true, Already: true})
		return
	}
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		reason = "用户清空上下文"
	}
	if err := session.Kill(reason); err != nil {
		if errors.Is(err, store.ErrKilled) {
			span.SetStatus(codes.Ok, "")
			writeJSON(w, http.StatusOK, clearResponse{ID: session.ID(), Cleared: true, Killed: true, Already: true})
			return
		}
		span.RecordError(err)
		span.SetStatus(codes.Error, "清空失败")
		writeError(w, http.StatusInternalServerError, "清空失败："+err.Error())
		return
	}
	span.SetStatus(codes.Ok, "")
	writeJSON(w, http.StatusOK, clearResponse{ID: session.ID(), Cleared: true, Killed: true})
}
