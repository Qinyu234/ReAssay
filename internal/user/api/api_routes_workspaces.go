package api

import (
	"net/http"

	"reassay/internal/user/workspace"
)

type workspaceOperationInput struct {
	Source string `json:"source"`
}

func (s *Server) registerWorkspaceRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/workspaces", s.listWorkspaces)
	mux.HandleFunc("POST /api/workspaces", s.createWorkspace)
	mux.HandleFunc("GET /api/workspaces/{id}", s.getWorkspace)
	mux.HandleFunc("POST /api/workspaces/{id}/operations", s.executeWorkspaceOperation)
	mux.HandleFunc("GET /api/workspaces/{id}/operations", s.listWorkspaceOperations)
	mux.HandleFunc("GET /api/operations/{id}", s.getWorkspaceOperation)
	mux.HandleFunc("POST /api/operations/{id}/undo", s.undoWorkspaceOperation)
}

func (s *Server) listWorkspaces(w http.ResponseWriter, r *http.Request) {
	items, err := s.workspaces.List(r.Context(), callerFromContext(r.Context()))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeItems(w, items)
}

func (s *Server) createWorkspace(w http.ResponseWriter, r *http.Request) {
	var in workspace.Registration
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	created, err := s.workspaces.Register(r.Context(), callerFromContext(r.Context()), in)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) getWorkspace(w http.ResponseWriter, r *http.Request) {
	found, err := s.workspaces.Get(r.Context(), callerFromContext(r.Context()), r.PathValue("id"))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, found)
}

func (s *Server) executeWorkspaceOperation(w http.ResponseWriter, r *http.Request) {
	var in workspaceOperationInput
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	operation, err := s.workspaces.Execute(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), in.Source)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, operation)
}

func (s *Server) listWorkspaceOperations(w http.ResponseWriter, r *http.Request) {
	limit, err := queryInt(r, "limit")
	if err != nil {
		writeAPIError(w, failureInvalidInput)
		return
	}
	after, err := queryUint64Default(r, "after")
	if err != nil {
		writeAPIError(w, failureInvalidInput)
		return
	}
	page, err := s.workspaces.ListOperationsPage(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), after, limit)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, page)
}

func (s *Server) getWorkspaceOperation(w http.ResponseWriter, r *http.Request) {
	operation, err := s.workspaces.GetOperation(r.Context(), callerFromContext(r.Context()), r.PathValue("id"))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, operation)
}

func (s *Server) undoWorkspaceOperation(w http.ResponseWriter, r *http.Request) {
	operation, err := s.workspaces.Undo(r.Context(), callerFromContext(r.Context()), r.PathValue("id"))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, operation)
}
