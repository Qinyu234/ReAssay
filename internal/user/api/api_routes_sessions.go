package api

import (
	"net/http"

	"reassay/internal/kernel/tape"
)

type createSessionInput struct {
	Title       string `json:"title"`
	ProjectID   string `json:"project_id"`
	WorkspaceID string `json:"workspace_id"`
	ParentID    string `json:"parent_id"`
	LineageKind string `json:"lineage_kind"`
	LineageSeq  int    `json:"lineage_seq"`
}

type appendSessionInput struct {
	ExpectedSeq uint64 `json:"expected_seq"`
	Kind        string `json:"kind"`
	Content     string `json:"content"`
}

type sendSessionInput struct {
	ExpectedSeq           uint64 `json:"expected_seq"`
	IdempotencyKey        string `json:"idempotency_key"`
	ConfigurationID       string `json:"configuration_id"`
	ConfigurationRevision int    `json:"configuration_revision"`
	WorkspaceID           string `json:"workspace_id"`
	Content               string `json:"content"`
}

func (s *Server) registerSessionRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/sessions", s.listSessions)
	mux.HandleFunc("POST /api/sessions", s.createSession)
	mux.HandleFunc("GET /api/sessions/{id}", s.getSession)
	mux.HandleFunc("GET /api/sessions/{id}/events", s.readSessionEvents)
	mux.HandleFunc("GET /api/sessions/{id}/grep", s.grepSession)
	mux.HandleFunc("POST /api/sessions/{id}/append", s.appendSessionEvent)
	mux.HandleFunc("POST /api/sessions/{id}/send", s.sendSession)
	mux.HandleFunc("POST /api/sessions/{id}/archive", s.archiveSession)
}

func (s *Server) listSessions(w http.ResponseWriter, r *http.Request) {
	projectID := r.URL.Query().Get("project_id")
	var items []tape.Session
	var err error
	if projectID != "" {
		if _, err := s.projects.Get(r.Context(), callerFromContext(r.Context()), projectID); err != nil {
			writeFailure(w, err)
			return
		}
		items, err = s.sessions.ListByProject(r.Context(), callerFromContext(r.Context()), projectID)
	} else {
		items, err = s.sessions.List(r.Context(), callerFromContext(r.Context()))
	}
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeItems(w, items)
}

func (s *Server) createSession(w http.ResponseWriter, r *http.Request) {
	var in createSessionInput
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	created, err := s.sessions.Create(r.Context(), callerFromContext(r.Context()), tape.CreateInput{
		Title:       in.Title,
		ProjectID:   in.ProjectID,
		WorkspaceID: in.WorkspaceID,
		ParentID:    in.ParentID,
		LineageKind: in.LineageKind,
		LineageSeq:  in.LineageSeq,
	})
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) getSession(w http.ResponseWriter, r *http.Request) {
	found, err := s.sessions.Get(r.Context(), callerFromContext(r.Context()), r.PathValue("id"))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, found)
}

func (s *Server) readSessionEvents(w http.ResponseWriter, r *http.Request) {
	after, err := queryUint64(r, "after")
	if err != nil {
		writeAPIError(w, failureInvalidInput)
		return
	}
	limit, err := queryInt(r, "limit")
	if err != nil {
		writeAPIError(w, failureInvalidInput)
		return
	}
	view, err := s.sessions.Read(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), tape.EventRange{
		After: after,
		Limit: limit,
	})
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) grepSession(w http.ResponseWriter, r *http.Request) {
	limit, err := queryInt(r, "limit")
	if err != nil {
		writeAPIError(w, failureInvalidInput)
		return
	}
	items, err := s.sessions.Grep(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), r.URL.Query().Get("q"), limit)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeItems(w, items)
}

func (s *Server) appendSessionEvent(w http.ResponseWriter, r *http.Request) {
	var in appendSessionInput
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	event, err := s.sessions.Append(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), tape.AppendInput{
		ExpectedSeq: in.ExpectedSeq,
		Kind:        in.Kind,
		Content:     in.Content,
	})
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, event)
}

func (s *Server) sendSession(w http.ResponseWriter, r *http.Request) {
	var in sendSessionInput
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	deadlineRequest, cancel := s.withTurnDeadline(r)
	defer cancel()
	turn, err := s.sessions.Send(deadlineRequest.Context(), callerFromContext(r.Context()), r.PathValue("id"), tape.SendInput{
		ExpectedSeq:           in.ExpectedSeq,
		IdempotencyKey:        in.IdempotencyKey,
		ConfigurationID:       in.ConfigurationID,
		ConfigurationRevision: in.ConfigurationRevision,
		WorkspaceID:           in.WorkspaceID,
		Content:               in.Content,
	})
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, turn)
}

func (s *Server) archiveSession(w http.ResponseWriter, r *http.Request) {
	archived, err := s.sessions.Archive(r.Context(), callerFromContext(r.Context()), r.PathValue("id"))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, archived)
}
