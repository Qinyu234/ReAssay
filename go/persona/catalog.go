package persona

import "sync"

type Catalog struct {
	mu       sync.RWMutex
	path     string
	skills   map[string][]Skill
	personas map[string][]Persona
}

type skillRecord struct {
	ID        string  `json:"id"`
	Revisions []Skill `json:"revisions"`
}

type personaRecord struct {
	ID        string    `json:"id"`
	Revisions []Persona `json:"revisions"`
}

type storedCatalog struct {
	Version  int             `json:"version"`
	Skills   []skillRecord   `json:"skills"`
	Personas []personaRecord `json:"personas"`
}
