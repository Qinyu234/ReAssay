package persona

import "fmt"

func (c *Catalog) PublishSkill(skill Skill, expected int64) (Skill, error) {
	if err := validateSkill(skill); err != nil {
		return Skill{}, err
	}
	if expected < 0 {
		return Skill{}, fmt.Errorf("%w: expected must not be negative", ErrInvalid)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	revisions := c.skills[skill.ID]
	if expected == 0 {
		if len(revisions) > 0 {
			return Skill{}, fmt.Errorf("%w: skill %q already exists", ErrConflict, skill.ID)
		}
		next := cloneSkill(skill)
		next.Revision = 1
		c.skills[skill.ID] = []Skill{next}
		if err := c.saveLocked(); err != nil {
			delete(c.skills, skill.ID)
			return Skill{}, err
		}
		return cloneSkill(next), nil
	}
	if int64(len(revisions)) != expected {
		return Skill{}, fmt.Errorf("%w: latest revision of skill %q is %d, not %d", ErrConflict, skill.ID, len(revisions), expected)
	}
	next := cloneSkill(skill)
	next.Revision = expected + 1
	c.skills[skill.ID] = append(revisions, next)
	if err := c.saveLocked(); err != nil {
		c.skills[skill.ID] = revisions
		return Skill{}, err
	}
	return cloneSkill(next), nil
}
