package configuration

import (
	"errors"

	"reassay/internal/alt/kernel/clock"
	"reassay/internal/alt/kernel/secret"
)

var (
	ErrNotFound     = errors.New("configuration: not found")
	ErrForbidden    = errors.New("configuration: forbidden")
	ErrInvalidInput = errors.New("configuration: invalid input")
)

type ProviderSettings struct {
	Provider    string           `json:"provider"`
	BaseURL     string           `json:"base_url,omitempty"`
	Model       string           `json:"model"`
	APIKeyEnv   string           `json:"api_key_env,omitempty"`
	SecretRef   secret.SecretRef `json:"secret_ref,omitzero"`
	Temperature *float64         `json:"temperature,omitempty"`
	MaxTokens   *int             `json:"max_tokens,omitempty"`
}

type ToolPolicy struct {
	AllowWorkspaceTools bool     `json:"allow_workspace_tools"`
	MaxToolRounds       int      `json:"max_tool_rounds"`
	RegisteredAtoms     []string `json:"registered_atoms,omitempty"`
	RegisteredGrammars  []string `json:"registered_grammars,omitempty"`
}

type WorkflowNode struct {
	ID        string   `json:"id"`
	Kind      string   `json:"kind"`
	Label     string   `json:"label"`
	Primitive string   `json:"primitive"`
	DependsOn []string `json:"depends_on,omitempty"`
}

type WorkflowSpec struct {
	Language   string         `json:"language"`
	Source     string         `json:"source"`
	SourceHash string         `json:"source_hash"`
	Nodes      []WorkflowNode `json:"nodes"`
}

type RevisionInput struct {
	Persona      string            `json:"persona,omitempty"`
	Skills       []string          `json:"skills,omitempty"`
	SystemPrompt string            `json:"system_prompt,omitempty"`
	Provider     ProviderSettings  `json:"provider"`
	Tools        ToolPolicy        `json:"tools"`
	Workflow     WorkflowSpec      `json:"workflow,omitzero"`
	Extensions   map[string]string `json:"extensions,omitempty"`
}

type Revision struct {
	Number       int               `json:"number"`
	Persona      string            `json:"persona,omitempty"`
	Skills       []string          `json:"skills,omitempty"`
	SystemPrompt string            `json:"system_prompt,omitempty"`
	Provider     ProviderSettings  `json:"provider"`
	Tools        ToolPolicy        `json:"tools"`
	Workflow     WorkflowSpec      `json:"workflow,omitzero"`
	Extensions   map[string]string `json:"extensions,omitempty"`
	CreatedAt    clock.Timestamp   `json:"created_at"`
}

type Configuration struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	CreatedAt clock.Timestamp `json:"created_at"`
	Revisions []Revision      `json:"revisions"`
}

type configurationProjection struct {
	Configurations map[string]Configuration `json:"configurations"`
	Order          []string                 `json:"order"`
}

type createdPayload struct {
	Name     string        `json:"name"`
	Revision RevisionInput `json:"revision"`
}

type revisionPayload struct {
	Revision RevisionInput `json:"revision"`
}
