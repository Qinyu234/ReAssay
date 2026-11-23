package host

import (
	"encoding/json"
	"errors"
	"net/http"

	"reassay/objects"
)

type objectsListResponse struct {
	Workspaces  []objects.Object `json:"workspaces"`
	Projects    []objects.Object `json:"projects"`
	Experiments []objects.Object `json:"experiments"`
}

type objectsFilteredResponse struct {
	Objects []objects.Object `json:"objects"`
}

type objectCreateRequest struct {
	Kind                      objects.Kind   `json:"kind"`
	Name                      string         `json:"name"`
	Root                      string         `json:"root"`
	WorkspaceID               string         `json:"workspaceId"`
	DefaultConfigurationID    string         `json:"defaultConfigurationId"`
	SessionIDs                []string       `json:"sessionIds"`
	ProjectID                 string         `json:"projectId"`
	CandidateConfigurationIDs []string       `json:"candidateConfigurationIds"`
	ScenarioSessionIDs        []string       `json:"scenarioSessionIds"`
	Status                    objects.Status `json:"status"`
}

type objectPatchRequest struct {
	ExpectedVersion           int64           `json:"expectedVersion"`
	Name                      *string         `json:"name"`
	Root                      *string         `json:"root"`
	WorkspaceID               *string         `json:"workspaceId"`
	DefaultConfigurationID    *string         `json:"defaultConfigurationId"`
	SessionIDs                *[]string       `json:"sessionIds"`
	ProjectID                 *string         `json:"projectId"`
	CandidateConfigurationIDs *[]string       `json:"candidateConfigurationIds"`
	ScenarioSessionIDs        *[]string       `json:"scenarioSessionIds"`
	Status                    *objects.Status `json:"status"`
}

func (s *Server) handleObjects(w http.ResponseWriter, r *http.Request) {
	if raw := r.URL.Query().Get("kind"); raw != "" {
		filtered, err := s.objects.List(objects.Kind(raw))
		if err != nil {
			writeObjectsError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, objectsFilteredResponse{Objects: filtered})
		return
	}
	workspaces, err := s.objects.List(objects.KindWorkspace)
	if err != nil {
		writeObjectsError(w, err)
		return
	}
	projects, err := s.objects.List(objects.KindProject)
	if err != nil {
		writeObjectsError(w, err)
		return
	}
	experiments, err := s.objects.List(objects.KindExperiment)
	if err != nil {
		writeObjectsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, objectsListResponse{
		Workspaces: workspaces, Projects: projects, Experiments: experiments,
	})
}

func (s *Server) handleObjectCreate(w http.ResponseWriter, r *http.Request) {
	var req objectCreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	created, err := s.objects.Create(objects.Object{
		Kind:                      req.Kind,
		Name:                      req.Name,
		Root:                      req.Root,
		WorkspaceID:               req.WorkspaceID,
		DefaultConfigurationID:    req.DefaultConfigurationID,
		SessionIDs:                req.SessionIDs,
		ProjectID:                 req.ProjectID,
		CandidateConfigurationIDs: req.CandidateConfigurationIDs,
		ScenarioSessionIDs:        req.ScenarioSessionIDs,
		Status:                    req.Status,
	})
	if err != nil {
		writeObjectsError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) handleObjectGet(w http.ResponseWriter, r *http.Request) {
	obj, err := s.objects.Get(r.PathValue("id"))
	if err != nil {
		writeObjectsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, obj)
}

func (s *Server) handleObjectPatch(w http.ResponseWriter, r *http.Request) {
	var req objectPatchRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	updated, err := s.objects.Update(r.PathValue("id"), req.ExpectedVersion, func(obj *objects.Object) error {
		if req.Name != nil {
			obj.Name = *req.Name
		}
		if req.Root != nil {
			obj.Root = *req.Root
		}
		if req.WorkspaceID != nil {
			obj.WorkspaceID = *req.WorkspaceID
		}
		if req.DefaultConfigurationID != nil {
			obj.DefaultConfigurationID = *req.DefaultConfigurationID
		}
		if req.SessionIDs != nil {
			obj.SessionIDs = append([]string(nil), (*req.SessionIDs)...)
		}
		if req.ProjectID != nil {
			obj.ProjectID = *req.ProjectID
		}
		if req.CandidateConfigurationIDs != nil {
			obj.CandidateConfigurationIDs = append([]string(nil), (*req.CandidateConfigurationIDs)...)
		}
		if req.ScenarioSessionIDs != nil {
			obj.ScenarioSessionIDs = append([]string(nil), (*req.ScenarioSessionIDs)...)
		}
		if req.Status != nil {
			obj.Status = *req.Status
		}
		return nil
	})
	if err != nil {
		writeObjectsError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) handleObjectDelete(w http.ResponseWriter, r *http.Request) {
	if err := s.objects.Delete(r.PathValue("id")); err != nil {
		writeObjectsError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func writeObjectsError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, objects.ErrInvalid):
		writeError(w, http.StatusBadRequest, "invalid object")
	case errors.Is(err, objects.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, objects.ErrConflict):
		writeError(w, http.StatusConflict, "version conflict")
	default:
		writeError(w, http.StatusInternalServerError, "objects unavailable")
	}
}
