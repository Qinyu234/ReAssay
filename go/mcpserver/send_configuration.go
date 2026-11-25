package mcpserver

import (
	"reassay/configuration"
	"reassay/persona"
)

type sendConfiguration struct {
	ID       string `json:"id"`
	Revision int64  `json:"revision"`
	Digest   string `json:"digest,omitempty"`
}

type sendConfigurationBinding struct {
	ID              string   `json:"id"`
	Revision        int64    `json:"revision"`
	Digest          string   `json:"digest,omitempty"`
	PersonaID       string   `json:"persona_id,omitempty"`
	PersonaRevision int64    `json:"persona_revision,omitempty"`
	PersonaDigest   string   `json:"persona_digest,omitempty"`
	Tools           []string `json:"tools,omitempty"`
}

type boundConfiguration struct {
	ID              string
	Revision        configuration.Revision
	Digest          string
	MaxSteps        int
	MaxTokens       int
	Temperature     *float64
	PersonaID       string
	PersonaRevision int64
	PersonaDigest   string
	Prompt          string
	Instructions    []string
	Skills          []persona.ResolvedSkill
	ToolIDs         map[string]bool
	RestrictTools   bool
}
