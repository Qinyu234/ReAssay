package api

import (
	"net/http"
	"strconv"
	"strings"
)

func (s *Server) registerExtendedRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/operations/{id}/eligibility", s.getOperationEligibility)
	mux.HandleFunc("GET /api/workspaces/{id}/files/{path...}", s.getWorkspaceFile)
	mux.HandleFunc("POST /api/projects/{id}/workflow", s.replaceProjectWorkflow)
}

func (s *Server) getOperationEligibility(w http.ResponseWriter, r *http.Request) {
	verdict, err := s.workspaces.Eligibility(r.Context(), callerFromContext(r.Context()), r.PathValue("id"))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, verdict)
}

func (s *Server) getWorkspaceFile(w http.ResponseWriter, r *http.Request) {
	withText := strings.EqualFold(r.URL.Query().Get("text"), "1") || strings.EqualFold(r.URL.Query().Get("include_text"), "true")
	view, err := s.workspaces.FileView(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), r.PathValue("path"), withText)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

type projectWorkflowInput struct {
	ConfigurationID string `json:"configuration_id"`
	Revision        int    `json:"revision"`
}

func (s *Server) replaceProjectWorkflow(w http.ResponseWriter, r *http.Request) {
	var in projectWorkflowInput
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	view, err := s.projects.ReplaceWorkflow(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), in.ConfigurationID, in.Revision)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func queryUint64Default(r *http.Request, name string) (uint64, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return 0, nil
	}
	return strconv.ParseUint(raw, 10, 64)
}
