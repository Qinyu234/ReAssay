package modelserver

import (
	"net/http"
	"strconv"

	"reassay/store"
)

func (s *Server) handleSessionCreate(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	var req CreateSessionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeServiceError(w, err)
		return
	}
	session, err := s.sessions.Create(req.Cwd, req.Provider, req.Model)
	if err != nil {
		writeServiceError(w, storeError(err))
		return
	}
	writeJSON(w, http.StatusCreated, summarizeSession(session))
}

func (s *Server) handleSessionRead(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	session, err := s.sessions.Load(r.PathValue("id"))
	if err != nil {
		writeServiceError(w, storeError(err))
		return
	}
	writeJSON(w, http.StatusOK, viewSession(session))
}

func (s *Server) handleSessionSearch(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	limit, err := searchLimit(r.URL.Query().Get("limit"))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	sessions, err := s.sessions.Search(r.URL.Query().Get("q"), limit)
	if err != nil {
		writeServiceError(w, storeError(err))
		return
	}
	out := make([]SessionSummary, 0, len(sessions))
	for _, session := range sessions {
		out = append(out, summarizeSession(session))
	}
	writeJSON(w, http.StatusOK, map[string]any{"sessions": out})
}

func searchLimit(raw string) (int, error) {
	if raw == "" {
		return 50, nil
	}
	limit, err := strconv.Atoi(raw)
	if err != nil || limit <= 0 {
		return 0, fail(errInvalid, "limit must be a positive integer")
	}
	return limit, nil
}

func (s *Server) handleSessionAppend(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	var req AppendSessionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeServiceError(w, err)
		return
	}
	id := r.PathValue("id")
	session, err := s.sessions.Load(id)
	if err != nil {
		writeServiceError(w, storeError(err))
		return
	}
	if session.Killed() {
		writeServiceError(w, storeError(store.ErrKilled))
		return
	}
	events, err := prepareAppend(req.Events)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	unlock := s.locks.acquire(id)
	defer unlock()
	session, err = s.sessions.Load(id)
	if err != nil {
		writeServiceError(w, storeError(err))
		return
	}
	if err := s.sessions.Append(session, events...); err != nil {
		writeServiceError(w, storeError(err))
		return
	}
	writeJSON(w, http.StatusOK, viewSession(session))
}

func (s *Server) handleSessionKill(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	var req KillSessionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeServiceError(w, err)
		return
	}
	id := r.PathValue("id")
	unlock := s.locks.acquire(id)
	defer unlock()
	session, err := s.sessions.Load(id)
	if err != nil {
		writeServiceError(w, storeError(err))
		return
	}
	if err := session.Kill(req.Reason); err != nil {
		writeServiceError(w, storeError(err))
		return
	}
	writeJSON(w, http.StatusOK, viewSession(session))
}

func (s *Server) handleSessionSend(w http.ResponseWriter, r *http.Request) {
	if !s.require(w, r) {
		return
	}
	var req SendSessionRequest
	if err := decodeJSON(r, &req); err != nil {
		writeServiceError(w, err)
		return
	}
	response, err := s.sendSession(r.Context(), r.PathValue("id"), req)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, response)
}

func prepareAppend(requests []AppendEventRequest) ([]store.Event, error) {
	if len(requests) == 0 {
		return nil, fail(errInvalid, "events must not be empty")
	}
	events := make([]store.Event, 0, len(requests))
	for _, request := range requests {
		if err := validateAppend(request); err != nil {
			return nil, err
		}
		events = append(events, toStoreEvent(request))
	}
	return events, nil
}
