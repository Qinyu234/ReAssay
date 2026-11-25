package mcpserver

import (
	"fmt"
	"strings"

	"reassay/persona"
)

func (s *Server) subagentConfiguration(parent *boundConfiguration, personaID string) (*boundConfiguration, string) {
	if personaID == "" {
		return parent, ""
	}
	if s.personas == nil {
		return nil, "persona catalog is not open"
	}
	if err := s.reloadPersonas(); err != nil {
		return nil, err.Error()
	}
	resolved, err := s.personas.Resolve(personaID, 0, nil)
	if err != nil {
		return nil, "no such persona: " + err.Error()
	}
	if parent != nil && parent.RestrictTools {
		for _, name := range resolved.Tools {
			if !parent.ToolIDs[name] {
				return nil, fmt.Sprintf("subagent persona %q has tool %q outside the parent's scope", personaID, name)
			}
		}
	}
	child := &boundConfiguration{
		ID: configurationID(parent), Digest: configurationDigest(parent),
		PersonaID: resolved.PersonaID, PersonaRevision: resolved.PersonaRevision,
		PersonaDigest: resolved.Digest, Prompt: resolved.Prompt,
		Instructions: append([]string(nil), resolved.Instructions...),
		Skills:       append([]persona.ResolvedSkill(nil), resolved.Skills...),
		ToolIDs:      make(map[string]bool), RestrictTools: true,
	}
	if parent != nil {
		child.Revision = parent.Revision
		child.MaxSteps = parent.MaxSteps
		child.MaxTokens = parent.MaxTokens
		child.Temperature = parent.Temperature
	}
	for _, name := range resolved.Tools {
		child.ToolIDs[name] = true
	}
	return child, ""
}
