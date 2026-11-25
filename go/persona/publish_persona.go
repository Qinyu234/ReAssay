package persona

import "fmt"

func (c *Catalog) PublishPersona(value Persona, expected int64) (Persona, error) {
	if err := validatePersona(value); err != nil {
		return Persona{}, err
	}
	if expected < 0 {
		return Persona{}, fmt.Errorf("%w: expected must not be negative", ErrInvalid)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, ref := range value.Skills {
		revisions, ok := c.skills[ref.ID]
		if !ok || len(revisions) == 0 {
			return Persona{}, fmt.Errorf("%w: persona %q references unknown skill %q", ErrInvalid, value.ID, ref.ID)
		}
		if ref.Revision > int64(len(revisions)) {
			return Persona{}, fmt.Errorf("%w: persona %q references skill %q revision %d, latest is %d",
				ErrInvalid, value.ID, ref.ID, ref.Revision, len(revisions))
		}
	}
	revisions := c.personas[value.ID]
	if expected == 0 {
		if len(revisions) > 0 {
			return Persona{}, fmt.Errorf("%w: persona %q already exists", ErrConflict, value.ID)
		}
		next := clonePersona(value)
		next.Revision = 1
		c.personas[value.ID] = []Persona{next}
		if err := c.saveLocked(); err != nil {
			delete(c.personas, value.ID)
			return Persona{}, err
		}
		return clonePersona(next), nil
	}
	if int64(len(revisions)) != expected {
		return Persona{}, fmt.Errorf("%w: latest revision of persona %q is %d, not %d", ErrConflict, value.ID, len(revisions), expected)
	}
	next := clonePersona(value)
	next.Revision = expected + 1
	c.personas[value.ID] = append(revisions, next)
	if err := c.saveLocked(); err != nil {
		c.personas[value.ID] = revisions
		return Persona{}, err
	}
	return clonePersona(next), nil
}
