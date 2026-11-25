package persona

import (
	"fmt"
	"sort"
)

func (c *Catalog) ListSkills() []Skill {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Skill, 0, len(c.skills))
	for _, revisions := range c.skills {
		out = append(out, cloneSkill(revisions[len(revisions)-1]))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (c *Catalog) Skill(id string, revision int64) (Skill, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.skillLocked(id, revision)
}

func (c *Catalog) skillLocked(id string, revision int64) (Skill, error) {
	if !validID(id) {
		return Skill{}, fmt.Errorf("%w: skill id %q", ErrInvalid, id)
	}
	if revision < 0 {
		return Skill{}, fmt.Errorf("%w: revision must not be negative", ErrInvalid)
	}
	revisions, ok := c.skills[id]
	if !ok {
		return Skill{}, fmt.Errorf("%w: skill %q", ErrNotFound, id)
	}
	if revision == 0 {
		revision = int64(len(revisions))
	}
	if revision > int64(len(revisions)) {
		return Skill{}, fmt.Errorf("%w: skill %q revision %d", ErrNotFound, id, revision)
	}
	return cloneSkill(revisions[revision-1]), nil
}
