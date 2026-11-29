package api

import (
	"net/http"

	"reassay/internal/kernel/configuration"
)

type createConfigurationInput struct {
	Name     string                      `json:"name"`
	Revision configuration.RevisionInput `json:"revision"`
}

func (s *Server) registerConfigurationRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/configurations", s.listConfigurations)
	mux.HandleFunc("POST /api/configurations", s.createConfiguration)
	mux.HandleFunc("GET /api/configurations/{id}", s.getConfiguration)
	mux.HandleFunc("POST /api/configurations/{id}/revisions", s.addConfigurationRevision)
}

func (s *Server) listConfigurations(w http.ResponseWriter, r *http.Request) {
	items, err := s.configurations.List(r.Context(), callerFromContext(r.Context()))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeItems(w, items)
}

func (s *Server) createConfiguration(w http.ResponseWriter, r *http.Request) {
	var in createConfigurationInput
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	created, err := s.configurations.Create(r.Context(), callerFromContext(r.Context()), in.Name, in.Revision)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) getConfiguration(w http.ResponseWriter, r *http.Request) {
	found, err := s.configurations.Get(r.Context(), callerFromContext(r.Context()), r.PathValue("id"))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, found)
}

func (s *Server) addConfigurationRevision(w http.ResponseWriter, r *http.Request) {
	var in configuration.RevisionInput
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	updated, err := s.configurations.AddRevision(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), in)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}
