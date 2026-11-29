package workspace

import "reassay/internal/kernel/clock"

type Registration struct {
	Name string `json:"name"`
	Root string `json:"root"`
}

type Workspace struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Root         string          `json:"root"`
	RegisteredAt clock.Timestamp `json:"registered_at"`
}
