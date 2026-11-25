package persona

import (
	"fmt"
	"sort"
)

func (c *Catalog) ListPersonas() []Persona {
	c.mu.RLock()
	defer c.mu.RUnlock()
	out := make([]Persona, 0, len(c.personas))
	for _, revisions := range c.personas {
		out = append(out, clonePersona(revisions[len(revisions)-1]))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func (c *Catalog) Persona(id string, revision int64) (Persona, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.personaLocked(id, revision)
}

func (c *Catalog) personaLocked(id string, revision int64) (Persona, error) {
	if !validID(id) {
		return Persona{}, fmt.Errorf("%w: persona id %q", ErrInvalid, id)
	}
	if revision < 0 {
		return Persona{}, fmt.Errorf("%w: revision must not be negative", ErrInvalid)
	}
	revisions, ok := c.personas[id]
	if !ok {
		return Persona{}, fmt.Errorf("%w: persona %q", ErrNotFound, id)
	}
	if revision == 0 {
		revision = int64(len(revisions))
	}
	if revision > int64(len(revisions)) {
		return Persona{}, fmt.Errorf("%w: persona %q revision %d", ErrNotFound, id, revision)
	}
	return clonePersona(revisions[revision-1]), nil
}
