package host

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"reassay/configuration"
)

type configurationsListResponse struct {
	Configurations []configuration.Configuration `json:"configurations"`
}

type configurationResponse struct {
	Configuration configuration.Configuration `json:"configuration"`
	Revision      configuration.Revision      `json:"revision"`
}

type configurationRevisionsResponse struct {
	Revisions []configuration.RevisionMeta `json:"revisions"`
}

type configurationRevisionRequest struct {
	Provider     string                    `json:"provider"`
	Model        string                    `json:"model"`
	Persona      string                    `json:"persona"`
	Instructions []string                  `json:"instructions"`
	Components   []configuration.Component `json:"components"`
	Budget       configuration.Budget      `json:"budget"`
	Params       configuration.Params      `json:"params"`
}

type configurationCreateRequest struct {
	Name string `json:"name"`
	configurationRevisionRequest
}

type configurationPublishRequest struct {
	ExpectedRevision int64  `json:"expectedRevision"`
	Name             string `json:"name"`
	configurationRevisionRequest
}

func (r configurationRevisionRequest) revision() configuration.Revision {
	return configuration.Revision{
		Provider:     r.Provider,
		Model:        r.Model,
		Persona:      r.Persona,
		Instructions: r.Instructions,
		Components:   r.Components,
		Budget:       r.Budget,
		Params:       r.Params,
	}
}

func (s *Server) handleConfigurations(w http.ResponseWriter, r *http.Request) {
	list, err := s.configurations.List()
	if err != nil {
		writeConfigurationsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, configurationsListResponse{Configurations: list})
}

func (s *Server) handleConfigurationCreate(w http.ResponseWriter, r *http.Request) {
	var req configurationCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	created, revision, err := s.configurations.Create(req.Name, req.configurationRevisionRequest.revision())
	if err != nil {
		writeConfigurationsError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, configurationResponse{Configuration: created, Revision: revision})
}

func (s *Server) handleConfigurationGet(w http.ResponseWriter, r *http.Request) {
	got, revision, err := s.configurations.Get(r.PathValue("id"))
	if err != nil {
		writeConfigurationsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, configurationResponse{Configuration: got, Revision: revision})
}

func (s *Server) handleConfigurationRevisions(w http.ResponseWriter, r *http.Request) {
	revisions, err := s.configurations.Revisions(r.PathValue("id"))
	if err != nil {
		writeConfigurationsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, configurationRevisionsResponse{Revisions: revisions})
}

func (s *Server) handleConfigurationRevision(w http.ResponseWriter, r *http.Request) {
	raw := r.PathValue("revision")
	number, err := strconv.ParseInt(raw, 10, 64)
	if err != nil {
		writeError(w, http.StatusBadRequest, "bad revision")
		return
	}
	got, _, err := s.configurations.Get(r.PathValue("id"))
	if err != nil {
		writeConfigurationsError(w, err)
		return
	}
	revision, err := s.configurations.Revision(r.PathValue("id"), number)
	if err != nil {
		writeConfigurationsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, configurationResponse{Configuration: got, Revision: revision})
}

func (s *Server) handleConfigurationPublish(w http.ResponseWriter, r *http.Request) {
	var req configurationPublishRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	got, revision, err := s.configurations.Publish(
		r.PathValue("id"),
		req.ExpectedRevision,
		req.Name,
		req.configurationRevisionRequest.revision(),
	)
	if err != nil {
		writeConfigurationsError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, configurationResponse{Configuration: got, Revision: revision})
}

func writeConfigurationsError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, configuration.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid configuration")
	case errors.Is(err, configuration.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, configuration.ErrConflict):
		writeError(w, http.StatusConflict, "revision conflict")
	default:
		writeError(w, http.StatusInternalServerError, "configurations unavailable")
	}
}
