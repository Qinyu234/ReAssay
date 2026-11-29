package api

import (
	"net/http"

	"reassay/internal/user/project"
)

type projectInput struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

type projectMemberInput struct {
	WorkspaceID string `json:"workspace_id"`
	Position    int    `json:"position"`
}

func (s *Server) registerProjectRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /api/projects", s.listProjects)
	mux.HandleFunc("POST /api/projects", s.createProject)
	mux.HandleFunc("GET /api/projects/{id}", s.getProject)
	mux.HandleFunc("PATCH /api/projects/{id}", s.updateProject)
	mux.HandleFunc("POST /api/projects/{id}/members", s.addProjectMember)
	mux.HandleFunc("DELETE /api/projects/{id}/members/{workspace_id}", s.removeProjectMember)
}

func (s *Server) listProjects(w http.ResponseWriter, r *http.Request) {
	items, err := s.projects.List(r.Context(), callerFromContext(r.Context()))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeItems(w, items)
}

func (s *Server) createProject(w http.ResponseWriter, r *http.Request) {
	var in projectInput
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	created, err := s.projects.Create(r.Context(), callerFromContext(r.Context()), project.ProjectInput{
		Name:        in.Name,
		Description: in.Description,
	})
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

func (s *Server) getProject(w http.ResponseWriter, r *http.Request) {
	found, err := s.projects.Get(r.Context(), callerFromContext(r.Context()), r.PathValue("id"))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, found)
}

func (s *Server) updateProject(w http.ResponseWriter, r *http.Request) {
	var in projectInput
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	updated, err := s.projects.Update(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), project.ProjectInput{
		Name:        in.Name,
		Description: in.Description,
	})
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

func (s *Server) addProjectMember(w http.ResponseWriter, r *http.Request) {
	var in projectMemberInput
	if err := decodeJSON(r, &in); err != nil {
		writeFailure(w, err)
		return
	}
	view, err := s.projects.AddMember(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), in.WorkspaceID, in.Position)
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}

func (s *Server) removeProjectMember(w http.ResponseWriter, r *http.Request) {
	view, err := s.projects.RemoveMember(r.Context(), callerFromContext(r.Context()), r.PathValue("id"), r.PathValue("workspace_id"))
	if err != nil {
		writeFailure(w, err)
		return
	}
	writeJSON(w, http.StatusOK, view)
}
