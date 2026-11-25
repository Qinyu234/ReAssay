package persona

import (
	"fmt"
	"strings"
)

func validateSkill(skill Skill) error {
	if !validID(skill.ID) {
		return fmt.Errorf("%w: skill id %q", ErrInvalid, skill.ID)
	}
	if strings.TrimSpace(skill.Name) == "" {
		return fmt.Errorf("%w: skill %q is missing a name", ErrInvalid, skill.ID)
	}
	if strings.TrimSpace(skill.Instructions) == "" {
		return fmt.Errorf("%w: skill %q is missing instructions", ErrInvalid, skill.ID)
	}
	for _, tool := range skill.Tools {
		if strings.TrimSpace(tool) == "" {
			return fmt.Errorf("%w: skill %q has an empty tool name", ErrInvalid, skill.ID)
		}
	}
	return nil
}

func validatePersona(value Persona) error {
	if !validID(value.ID) {
		return fmt.Errorf("%w: persona id %q", ErrInvalid, value.ID)
	}
	if strings.TrimSpace(value.Name) == "" {
		return fmt.Errorf("%w: persona %q is missing a name", ErrInvalid, value.ID)
	}
	if strings.TrimSpace(value.Prompt) == "" {
		return fmt.Errorf("%w: persona %q is missing a prompt", ErrInvalid, value.ID)
	}
	for _, ref := range value.Skills {
		if !validID(ref.ID) {
			return fmt.Errorf("%w: persona %q references invalid skill id %q", ErrInvalid, value.ID, ref.ID)
		}
		if ref.Revision < 0 {
			return fmt.Errorf("%w: skill revision for persona %q must not be negative", ErrInvalid, value.ID)
		}
	}
	return nil
}

func validID(id string) bool {
	return idPattern.MatchString(id)
}
