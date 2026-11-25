package persona

type SkillRef struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
}

type Skill struct {
	ID           string   `json:"id"`
	Name         string   `json:"name"`
	Description  string   `json:"description"`
	Instructions string   `json:"instructions"`
	Tools        []string `json:"tools"`
	Revision     int64    `json:"revision"`
}

type Persona struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Prompt      string     `json:"prompt"`
	Skills      []SkillRef `json:"skills"`
	Revision    int64      `json:"revision"`
}

type ResolvedSkill struct {
	ID           string   `json:"id"`
	Revision     int64    `json:"revision"`
	Instructions string   `json:"instructions"`
	Tools        []string `json:"tools"`
}

type Resolved struct {
	PersonaID       string          `json:"persona_id"`
	PersonaRevision int64           `json:"persona_revision"`
	Prompt          string          `json:"prompt"`
	Skills          []ResolvedSkill `json:"skills"`
	Instructions    []string        `json:"instructions"`
	Tools           []string        `json:"tools"`
	Digest          string          `json:"digest"`
}
