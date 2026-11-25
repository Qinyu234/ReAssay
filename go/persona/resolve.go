package persona

func (c *Catalog) Resolve(personaID string, revision int64, extra []SkillRef) (Resolved, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	persona, err := c.personaLocked(personaID, revision)
	if err != nil {
		return Resolved{}, err
	}
	refs := make([]SkillRef, 0, len(persona.Skills)+len(extra))
	refs = append(refs, persona.Skills...)
	refs = append(refs, extra...)
	resolved := Resolved{
		PersonaID: persona.ID, PersonaRevision: persona.Revision, Prompt: persona.Prompt,
	}
	seen := make(map[string]bool)
	tools := make(map[string]bool)
	for _, ref := range refs {
		if seen[ref.ID] {
			continue
		}
		seen[ref.ID] = true
		skill, err := c.skillLocked(ref.ID, ref.Revision)
		if err != nil {
			return Resolved{}, err
		}
		resolved.Skills = append(resolved.Skills, ResolvedSkill{
			ID: skill.ID, Revision: skill.Revision, Instructions: skill.Instructions,
			Tools: append([]string(nil), skill.Tools...),
		})
		resolved.Instructions = append(resolved.Instructions, skill.Instructions)
		for _, tool := range skill.Tools {
			if tools[tool] {
				continue
			}
			tools[tool] = true
			resolved.Tools = append(resolved.Tools, tool)
		}
	}
	resolved.Digest = digestResolved(resolved)
	return resolved, nil
}
