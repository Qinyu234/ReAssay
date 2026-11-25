package mcpserver

import (
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"reassay/configuration"
	"reassay/persona"
)

func (s *Server) resolveConfiguration(w http.ResponseWriter, ref *sendConfiguration) (*boundConfiguration, bool) {
	if ref == nil {
		return nil, true
	}
	if err := s.reloadPersonas(); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return nil, false
	}
	if s.configurations == nil {
		writeError(w, http.StatusNotFound, "configuration is not enabled: point -configurations at it when starting mcpserver")
		return nil, false
	}
	if strings.TrimSpace(ref.ID) == "" {
		writeError(w, http.StatusNotFound, "missing configuration id")
		return nil, false
	}
	if err := s.configurations.Reload(); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to reload configuration store: "+err.Error())
		return nil, false
	}
	revision, err := s.configurationRevision(ref)
	if err != nil {
		if errors.Is(err, configuration.ErrNotFound) {
			writeError(w, http.StatusNotFound, "no such configuration revision: "+err.Error())
			return nil, false
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return nil, false
	}
	digest, err := configuration.Digest(revision)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return nil, false
	}
	if ref.Digest != "" && ref.Digest != digest {
		writeError(w, http.StatusConflict, "configuration digest mismatch: request "+ref.Digest+", actual "+digest)
		return nil, false
	}
	bound := &boundConfiguration{ID: ref.ID, Revision: revision, Digest: digest}
	bindConfigurationBudget(bound)
	if err := s.bindConfiguration(bound); err != nil {
		writeError(w, http.StatusBadRequest, "failed to parse configuration: "+err.Error())
		return nil, false
	}
	return bound, true
}

func (s *Server) configurationRevision(ref *sendConfiguration) (configuration.Revision, error) {
	if ref.Revision <= 0 {
		_, revision, err := s.configurations.Get(ref.ID)
		return revision, err
	}
	return s.configurations.Revision(ref.ID, ref.Revision)
}

func bindConfigurationBudget(bound *boundConfiguration) {
	if bound.Revision.Budget.MaxSteps > 0 {
		bound.MaxSteps = int(bound.Revision.Budget.MaxSteps)
	}
	if bound.Revision.Params.MaxOutput > 0 {
		bound.MaxTokens = int(bound.Revision.Params.MaxOutput)
	}
	if bound.Revision.Params.Temperature > 0 {
		temperature := bound.Revision.Params.Temperature
		bound.Temperature = &temperature
	}
}

func (s *Server) bindConfiguration(bound *boundConfiguration) error {
	known, err := s.knownTools()
	if err != nil {
		return err
	}
	personaID, personaRevision, skillRefs, toolRefs, err := configurationComponents(bound.Revision.Components, strings.TrimSpace(bound.Revision.Persona))
	if err != nil {
		return err
	}
	bound.PersonaID = personaID
	bound.PersonaRevision = personaRevision
	if personaID != "" {
		return s.bindPersona(bound, known, skillRefs, toolRefs)
	}
	return s.bindStandaloneTools(bound, known, skillRefs, toolRefs)
}

func configurationComponents(components []configuration.Component, personaID string) (string, int64, []persona.SkillRef, []string, error) {
	var personaRevision int64
	skillRefs := make([]persona.SkillRef, 0)
	toolRefs := make([]string, 0)
	personaComponents := 0
	for _, component := range components {
		switch component.Kind {
		case "persona":
			personaComponents++
			if personaComponents > 1 {
				return "", 0, nil, nil, errors.New("configuration may contain at most one kind=persona component")
			}
			id := strings.TrimSpace(component.ID)
			if id == "" {
				return "", 0, nil, nil, errors.New("persona component is missing id")
			}
			revision, err := componentRevision(component.Version)
			if err != nil {
				return "", 0, nil, nil, err
			}
			if personaID != "" && personaID != id {
				return "", 0, nil, nil, fmt.Errorf("persona conflict: configuration says %q, component says %q", personaID, id)
			}
			personaID, personaRevision = id, revision
		case "skill":
			revision, err := componentRevision(component.Version)
			if err != nil {
				return "", 0, nil, nil, err
			}
			id := strings.TrimSpace(component.ID)
			if id == "" {
				return "", 0, nil, nil, errors.New("skill component is missing id")
			}
			skillRefs = append(skillRefs, persona.SkillRef{ID: id, Revision: revision})
		case "tool":
			toolRefs = append(toolRefs, strings.TrimSpace(component.ID))
		}
	}
	return personaID, personaRevision, skillRefs, toolRefs, nil
}

func componentRevision(version string) (int64, error) {
	value := strings.TrimSpace(version)
	if value == "" {
		return 0, nil
	}
	revision, err := strconv.ParseInt(value, 10, 64)
	if err != nil || revision < 0 {
		return 0, fmt.Errorf("component version %q is not a non-negative integer", version)
	}
	return revision, nil
}

func (s *Server) reloadPersonas() error {
	if s.personas == nil {
		return nil
	}
	if err := s.personas.Reload(); err != nil {
		return fmt.Errorf("mcpserver: failed to reload persona catalog: %w", err)
	}
	return nil
}

func (s *Server) knownTools() (map[string]bool, error) {
	tools := s.executor.Tools()
	known := make(map[string]bool, len(tools)+1)
	for _, tool := range tools {
		known[tool.Name] = true
	}
	known["subagent"] = true
	return known, nil
}
