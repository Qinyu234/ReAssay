package mcpserver

import (
	"errors"
	"fmt"

	"reassay/persona"
)

func (s *Server) bindPersona(bound *boundConfiguration, known map[string]bool, skillRefs []persona.SkillRef, toolRefs []string) error {
	if s.personas == nil {
		return errors.New("persona catalog is not open")
	}
	resolved, err := s.personas.Resolve(bound.PersonaID, bound.PersonaRevision, skillRefs)
	if err != nil {
		return err
	}
	bound.PersonaID = resolved.PersonaID
	bound.PersonaRevision = resolved.PersonaRevision
	bound.PersonaDigest = resolved.Digest
	bound.Prompt = resolved.Prompt
	bound.Instructions = append([]string(nil), resolved.Instructions...)
	bound.Skills = append([]persona.ResolvedSkill(nil), resolved.Skills...)
	bound.ToolIDs = make(map[string]bool, len(resolved.Tools))
	for _, name := range resolved.Tools {
		if !known[name] {
			return fmt.Errorf("persona %q references unknown tool %q", bound.PersonaID, name)
		}
		bound.ToolIDs[name] = true
	}
	bound.RestrictTools = true
	for _, name := range toolRefs {
		if !bound.ToolIDs[name] {
			return fmt.Errorf("tool %q is outside the scope granted to persona %q", name, bound.PersonaID)
		}
	}
	return nil
}

func (s *Server) bindStandaloneTools(bound *boundConfiguration, known map[string]bool, skillRefs []persona.SkillRef, toolRefs []string) error {
	if len(skillRefs) == 0 && len(toolRefs) == 0 {
		return nil
	}
	if s.personas == nil {
		return errors.New("persona catalog is not open")
	}
	bound.RestrictTools = true
	bound.ToolIDs = make(map[string]bool)
	for _, ref := range skillRefs {
		skill, err := s.personas.Skill(ref.ID, ref.Revision)
		if err != nil {
			return err
		}
		bound.Skills = append(bound.Skills, persona.ResolvedSkill{
			ID: skill.ID, Revision: skill.Revision, Instructions: skill.Instructions,
			Tools: append([]string(nil), skill.Tools...),
		})
		bound.Instructions = append(bound.Instructions, skill.Instructions)
		for _, name := range skill.Tools {
			if !known[name] {
				return fmt.Errorf("skill %q references unknown tool %q", skill.ID, name)
			}
			bound.ToolIDs[name] = true
		}
	}
	for _, name := range toolRefs {
		if name == "" {
			return errors.New("tool component is missing id")
		}
		if !known[name] {
			return fmt.Errorf("no such tool: %q", name)
		}
		bound.ToolIDs[name] = true
	}
	return nil
}
