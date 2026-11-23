package host

import (
	"encoding/json"
	"errors"
	"net/http"
	"path/filepath"
	"sort"
	"strconv"

	"reassay/persona"
	"reassay/world"
)

type personaSummary struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Revision    int64              `json:"revision"`
	Skills      []persona.SkillRef `json:"skills"`
}

type personasResponse struct {
	Personas []personaSummary `json:"personas"`
}

type personaDetailResponse struct {
	Persona persona.Persona `json:"persona"`
	Skills  []persona.Skill `json:"skills"`
	Tools   []string        `json:"tools"`
}

type personaPublishResponse struct {
	Persona persona.Persona `json:"persona"`
}

type skillSummary struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Revision    int64    `json:"revision"`
	Tools       []string `json:"tools"`
}

type skillsResponse struct {
	Skills []skillSummary `json:"skills"`
}

type skillPublishResponse struct {
	Skill persona.Skill `json:"skill"`
}

type personaWriteRequest struct {
	ID          string             `json:"id"`
	Name        string             `json:"name"`
	Description string             `json:"description"`
	Prompt      string             `json:"prompt"`
	Skills      []persona.SkillRef `json:"skills"`
	Expected    int64              `json:"expected"`
}

type skillWriteRequest struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Instructions string   `json:"instructions"`
	Tools        []string `json:"tools"`
	Expected     int64    `json:"expected"`
}

func (s *Server) openCatalog() (*persona.Catalog, error) {
	catalog, err := persona.Open(filepath.Join(s.root, world.StateDir, "personas.json"))
	if err != nil {
		return nil, err
	}
	if err := catalog.Reload(); err != nil {
		return nil, err
	}
	return catalog, nil
}

func (s *Server) handlePersonas(w http.ResponseWriter, r *http.Request) {
	catalog, err := s.openCatalog()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "catalog unavailable")
		return
	}
	list := catalog.ListPersonas()
	out := make([]personaSummary, 0, len(list))
	for _, value := range list {
		out = append(out, summarizePersona(value))
	}
	writeJSON(w, http.StatusOK, personasResponse{Personas: out})
}

func (s *Server) handlePersonaGet(w http.ResponseWriter, r *http.Request) {
	revision, ok := revisionQuery(w, r)
	if !ok {
		return
	}
	catalog, err := s.openCatalog()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "catalog unavailable")
		return
	}
	value, err := catalog.Persona(r.PathValue("id"), revision)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	skills := make([]persona.Skill, 0, len(value.Skills))
	tools := make(map[string]struct{})
	for _, ref := range value.Skills {
		skill, err := catalog.Skill(ref.ID, ref.Revision)
		if err != nil {
			writeCatalogError(w, err)
			return
		}
		skills = append(skills, skill)
		for _, tool := range skill.Tools {
			tools[tool] = struct{}{}
		}
	}
	names := make([]string, 0, len(tools))
	for tool := range tools {
		names = append(names, tool)
	}
	sort.Strings(names)
	writeJSON(w, http.StatusOK, personaDetailResponse{
		Persona: value, Skills: skills, Tools: names,
	})
}

func (s *Server) handleSkills(w http.ResponseWriter, r *http.Request) {
	catalog, err := s.openCatalog()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "catalog unavailable")
		return
	}
	list := catalog.ListSkills()
	out := make([]skillSummary, 0, len(list))
	for _, value := range list {
		out = append(out, summarizeSkill(value))
	}
	writeJSON(w, http.StatusOK, skillsResponse{Skills: out})
}

func (s *Server) handleSkillGet(w http.ResponseWriter, r *http.Request) {
	revision, ok := revisionQuery(w, r)
	if !ok {
		return
	}
	catalog, err := s.openCatalog()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "catalog unavailable")
		return
	}
	value, err := catalog.Skill(r.PathValue("id"), revision)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, skillPublishResponse{Skill: value})
}

func (s *Server) handlePersonaCreate(w http.ResponseWriter, r *http.Request) {
	var req personaWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if req.Expected != 0 {
		writeError(w, http.StatusBadRequest, "expected must be 0")
		return
	}
	s.publishPersona(w, r, req, true)
}

func (s *Server) handlePersonaPublish(w http.ResponseWriter, r *http.Request) {
	var req personaWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if req.Expected <= 0 {
		writeError(w, http.StatusBadRequest, "bad expected")
		return
	}
	s.publishPersona(w, r, req, false)
}

func (s *Server) publishPersona(w http.ResponseWriter, r *http.Request, req personaWriteRequest, create bool) {
	catalog, err := s.openCatalog()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "catalog unavailable")
		return
	}
	if err := ensureSkillRefs(catalog, req.Skills); err != nil {
		writeError(w, http.StatusBadRequest, "unknown skill")
		return
	}
	value := persona.Persona{
		ID:          req.ID,
		Name:        req.Name,
		Description: req.Description,
		Prompt:      req.Prompt,
		Skills:      req.Skills,
	}
	if value.Skills == nil {
		value.Skills = []persona.SkillRef{}
	}
	if !create {
		value.ID = r.PathValue("id")
	}
	published, err := catalog.PublishPersona(value, req.Expected)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, personaPublishResponse{Persona: published})
}

func (s *Server) handleSkillCreate(w http.ResponseWriter, r *http.Request) {
	var req skillWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if req.Expected != 0 {
		writeError(w, http.StatusBadRequest, "expected must be 0")
		return
	}
	s.publishSkill(w, r, req, true)
}

func (s *Server) handleSkillPublish(w http.ResponseWriter, r *http.Request) {
	var req skillWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "bad request")
		return
	}
	if req.Expected <= 0 {
		writeError(w, http.StatusBadRequest, "bad expected")
		return
	}
	s.publishSkill(w, r, req, false)
}

func (s *Server) publishSkill(w http.ResponseWriter, r *http.Request, req skillWriteRequest, create bool) {
	catalog, err := s.openCatalog()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "catalog unavailable")
		return
	}
	value := persona.Skill{
		ID:           req.ID,
		Name:         req.Name,
		Description:  req.Description,
		Instructions: req.Instructions,
		Tools:        req.Tools,
	}
	if value.Tools == nil {
		value.Tools = []string{}
	}
	if !create {
		value.ID = r.PathValue("id")
	}
	published, err := catalog.PublishSkill(value, req.Expected)
	if err != nil {
		writeCatalogError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, skillPublishResponse{Skill: published})
}

func summarizePersona(value persona.Persona) personaSummary {
	refs := value.Skills
	if refs == nil {
		refs = []persona.SkillRef{}
	}
	return personaSummary{
		ID: value.ID, Name: value.Name, Description: value.Description,
		Revision: value.Revision, Skills: refs,
	}
}

func summarizeSkill(value persona.Skill) skillSummary {
	tools := value.Tools
	if tools == nil {
		tools = []string{}
	}
	return skillSummary{
		ID: value.ID, Name: value.Name, Description: value.Description,
		Revision: value.Revision, Tools: tools,
	}
}

func ensureSkillRefs(catalog *persona.Catalog, refs []persona.SkillRef) error {
	for _, ref := range refs {
		if _, err := catalog.Skill(ref.ID, ref.Revision); err != nil {
			return err
		}
	}
	return nil
}

func revisionQuery(w http.ResponseWriter, r *http.Request) (int64, bool) {
	raw := r.URL.Query().Get("revision")
	if raw == "" {
		return 0, true
	}
	revision, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || revision < 0 {
		writeError(w, http.StatusBadRequest, "bad revision")
		return 0, false
	}
	return revision, true
}

func writeCatalogError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, persona.ErrInvalid):
		writeError(w, http.StatusBadRequest, "bad request")
	case errors.Is(err, persona.ErrNotFound):
		writeError(w, http.StatusNotFound, "not found")
	case errors.Is(err, persona.ErrConflict):
		writeError(w, http.StatusConflict, "revision conflict")
	default:
		writeError(w, http.StatusInternalServerError, "catalog unavailable")
	}
}
