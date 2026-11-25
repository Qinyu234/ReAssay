package persona

import "fmt"

func (c *Catalog) load(stored storedCatalog) error {
	for _, record := range stored.Skills {
		if !validID(record.ID) {
			return fmt.Errorf("%w: skill id %q", ErrInvalid, record.ID)
		}
		if len(record.Revisions) == 0 {
			return fmt.Errorf("%w: skill %q has no revisions", ErrInvalid, record.ID)
		}
		if _, exists := c.skills[record.ID]; exists {
			return fmt.Errorf("%w: skill %q is duplicated", ErrInvalid, record.ID)
		}
		revisions := make([]Skill, len(record.Revisions))
		for index, skill := range record.Revisions {
			if skill.ID != record.ID {
				return fmt.Errorf("%w: skill record %q contains %q", ErrInvalid, record.ID, skill.ID)
			}
			if skill.Revision != int64(index+1) {
				return fmt.Errorf("%w: revisions for skill %q are not contiguous", ErrInvalid, record.ID)
			}
			if err := validateSkill(skill); err != nil {
				return err
			}
			revisions[index] = cloneSkill(skill)
		}
		c.skills[record.ID] = revisions
	}
	for _, record := range stored.Personas {
		if !validID(record.ID) {
			return fmt.Errorf("%w: persona id %q", ErrInvalid, record.ID)
		}
		if len(record.Revisions) == 0 {
			return fmt.Errorf("%w: persona %q has no revisions", ErrInvalid, record.ID)
		}
		if _, exists := c.personas[record.ID]; exists {
			return fmt.Errorf("%w: persona %q is duplicated", ErrInvalid, record.ID)
		}
		revisions := make([]Persona, len(record.Revisions))
		for index, value := range record.Revisions {
			if value.ID != record.ID {
				return fmt.Errorf("%w: persona record %q contains %q", ErrInvalid, record.ID, value.ID)
			}
			if value.Revision != int64(index+1) {
				return fmt.Errorf("%w: revisions for persona %q are not contiguous", ErrInvalid, record.ID)
			}
			if err := validatePersona(value); err != nil {
				return err
			}
			revisions[index] = clonePersona(value)
		}
		c.personas[record.ID] = revisions
	}
	return nil
}
