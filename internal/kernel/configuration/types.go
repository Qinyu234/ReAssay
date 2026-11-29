package configuration

import (
	"errors"
	"fmt"
	"math"
	"net"
	"net/url"
	"strings"
	"unicode/utf8"

	"reassay/internal/kernel/clock"
)

const (
	configurationAggregate = "configuration"
	configurationIDPrefix  = "cfg"

	createdKind       = "configuration.created"
	revisionAddedKind = "configuration.revision_added"

	providerMock   = "mock"
	providerOpenAI = "openai"

	maxNameRunes           = 120
	maxExtensions          = 64
	maxExtensionKeyRunes   = 64
	maxExtensionValueBytes = 4 << 10
	maxEnvNameBytes        = 128
	maxToolRounds          = 16
	upperMaxTokens         = 1000000
	upperTemperature       = 2.0
)

var (
	ErrNotFound     = errors.New("configuration: not found")
	ErrForbidden    = errors.New("configuration: forbidden")
	ErrInvalidInput = errors.New("configuration: invalid input")
)

type ProviderSettings struct {
	Provider    string   `json:"provider"`
	BaseURL     string   `json:"base_url,omitempty"`
	Model       string   `json:"model"`
	APIKeyEnv   string   `json:"api_key_env,omitempty"`
	Temperature *float64 `json:"temperature,omitempty"`
	MaxTokens   *int     `json:"max_tokens,omitempty"`
}

type ToolPolicy struct {
	AllowWorkspaceTools bool `json:"allow_workspace_tools"`
	MaxToolRounds       int  `json:"max_tool_rounds"`
}

type RevisionInput struct {
	SystemPrompt string            `json:"system_prompt,omitempty"`
	Provider     ProviderSettings  `json:"provider"`
	Tools        ToolPolicy        `json:"tools"`
	Extensions   map[string]string `json:"extensions,omitempty"`
	Persona      *PersonaRef       `json:"persona,omitempty"`
	Skills       []SkillRef        `json:"skills,omitempty"`
	Workflow     *Workflow         `json:"workflow,omitempty"`
	Secrets      []SecretRef       `json:"secrets,omitempty"`
}

type Revision struct {
	Number       int               `json:"number"`
	SystemPrompt string            `json:"system_prompt,omitempty"`
	Provider     ProviderSettings  `json:"provider"`
	Tools        ToolPolicy        `json:"tools"`
	Extensions   map[string]string `json:"extensions,omitempty"`
	CreatedAt    clock.Timestamp   `json:"created_at"`
	Persona      *PersonaRef       `json:"persona,omitempty"`
	Skills       []SkillRef        `json:"skills,omitempty"`
	Workflow     *Workflow         `json:"workflow,omitempty"`
	Secrets      []SecretRef       `json:"secrets,omitempty"`
}

type Configuration struct {
	ID        string          `json:"id"`
	Name      string          `json:"name"`
	CreatedAt clock.Timestamp `json:"created_at"`
	Revisions []Revision      `json:"revisions"`
}

type configurationState struct {
	ID        string
	Name      string
	CreatedAt clock.Timestamp
	Revisions []revisionState
}

type revisionState struct {
	Number       int
	SystemPrompt string
	Provider     ProviderSettings
	Tools        ToolPolicy
	Extensions   map[string]string
	CreatedAt    clock.Timestamp
	Persona      *PersonaRef
	Skills       []SkillRef
	Workflow     *Workflow
	Secrets      []SecretRef
}

func cleanName(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || utf8.RuneCountInString(trimmed) > maxNameRunes {
		return "", fmt.Errorf("%w: name must contain 1..%d characters", ErrInvalidInput, maxNameRunes)
	}
	return trimmed, nil
}

func validName(name string) bool {
	return name != "" && strings.TrimSpace(name) == name && utf8.RuneCountInString(name) <= maxNameRunes
}

func validateRevisionInput(in RevisionInput) (RevisionInput, error) {
	provider, err := validateProvider(in.Provider)
	if err != nil {
		return RevisionInput{}, err
	}
	tools, err := validateTools(in.Tools)
	if err != nil {
		return RevisionInput{}, err
	}
	extensions, err := validateExtensions(in.Extensions)
	if err != nil {
		return RevisionInput{}, err
	}
	if err := validateAdditive(in); err != nil {
		return RevisionInput{}, fmt.Errorf("%w: %v", ErrInvalidInput, err)
	}
	return RevisionInput{
		SystemPrompt: in.SystemPrompt,
		Provider:     provider,
		Tools:        tools,
		Extensions:   extensions,
		Persona:      in.Persona,
		Skills:       in.Skills,
		Workflow:     in.Workflow,
		Secrets:      in.Secrets,
	}, nil
}

func validateProvider(in ProviderSettings) (ProviderSettings, error) {
	switch in.Provider {
	case providerMock:
	case providerOpenAI:
		if strings.TrimSpace(in.Model) == "" {
			return ProviderSettings{}, fmt.Errorf("%w: openai provider requires a model", ErrInvalidInput)
		}
		if in.BaseURL == "" {
			return ProviderSettings{}, fmt.Errorf("%w: openai provider requires a base URL", ErrInvalidInput)
		}
		if !validEnvName(in.APIKeyEnv) {
			return ProviderSettings{}, fmt.Errorf("%w: openai provider requires a valid api_key_env", ErrInvalidInput)
		}
	default:
		return ProviderSettings{}, fmt.Errorf("%w: provider must be %q or %q", ErrInvalidInput, providerMock, providerOpenAI)
	}
	if err := validateBaseURL(in.BaseURL); err != nil {
		return ProviderSettings{}, err
	}
	out := ProviderSettings{
		Provider: in.Provider,
		BaseURL:  in.BaseURL,
		Model:    in.Model,
	}
	if in.APIKeyEnv != "" {
		if !validEnvName(in.APIKeyEnv) {
			return ProviderSettings{}, fmt.Errorf("%w: api_key_env must be an environment variable name", ErrInvalidInput)
		}
		out.APIKeyEnv = in.APIKeyEnv
	}
	if in.Temperature != nil {
		temperature := *in.Temperature
		if math.IsNaN(temperature) || math.IsInf(temperature, 0) || temperature < 0 || temperature > upperTemperature {
			return ProviderSettings{}, fmt.Errorf("%w: temperature must be finite and in [0, %g]", ErrInvalidInput, upperTemperature)
		}
		out.Temperature = &temperature
	}
	if in.MaxTokens != nil {
		maxTokens := *in.MaxTokens
		if maxTokens < 1 || maxTokens > upperMaxTokens {
			return ProviderSettings{}, fmt.Errorf("%w: max_tokens must be in [1, %d]", ErrInvalidInput, upperMaxTokens)
		}
		out.MaxTokens = &maxTokens
	}
	return out, nil
}

func validateBaseURL(raw string) error {
	if raw == "" {
		return nil
	}
	if strings.TrimSpace(raw) != raw {
		return fmt.Errorf("%w: base_url must not contain surrounding whitespace", ErrInvalidInput)
	}
	parsed, err := url.Parse(raw)
	if err != nil || parsed.Host == "" || parsed.User != nil {
		return fmt.Errorf("%w: base_url must be an absolute URL without credentials", ErrInvalidInput)
	}
	if strings.ContainsAny(raw, "?#") || parsed.RawQuery != "" || parsed.Fragment != "" {
		return fmt.Errorf("%w: base_url must not contain a query or fragment", ErrInvalidInput)
	}
	scheme := strings.ToLower(parsed.Scheme)
	if scheme == "https" {
		return nil
	}
	if scheme == "http" && loopbackHost(parsed.Hostname()) {
		return nil
	}
	return fmt.Errorf("%w: base_url must use https or loopback http", ErrInvalidInput)
}

func loopbackHost(host string) bool {
	host = strings.ToLower(strings.TrimSuffix(host, "."))
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

func validEnvName(name string) bool {
	if len(name) == 0 || len(name) > maxEnvNameBytes {
		return false
	}
	if name[0] < 'A' || name[0] > 'Z' {
		return false
	}
	for i := 1; i < len(name); i++ {
		c := name[i]
		if !(c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_') {
			return false
		}
	}
	return true
}

func validateTools(in ToolPolicy) (ToolPolicy, error) {
	if in.MaxToolRounds < 0 || in.MaxToolRounds > maxToolRounds {
		return ToolPolicy{}, fmt.Errorf("%w: max_tool_rounds must be in [0, %d]", ErrInvalidInput, maxToolRounds)
	}
	if in.AllowWorkspaceTools && in.MaxToolRounds == 0 {
		return ToolPolicy{}, fmt.Errorf("%w: workspace tools require at least one tool round", ErrInvalidInput)
	}
	return in, nil
}

func validateExtensions(in map[string]string) (map[string]string, error) {
	if len(in) > maxExtensions {
		return nil, fmt.Errorf("%w: extensions must contain at most %d entries", ErrInvalidInput, maxExtensions)
	}
	if len(in) == 0 {
		return nil, nil
	}
	out := make(map[string]string, len(in))
	for key, value := range in {
		size := utf8.RuneCountInString(key)
		if size == 0 || size > maxExtensionKeyRunes {
			return nil, fmt.Errorf("%w: extension keys must contain 1..%d characters", ErrInvalidInput, maxExtensionKeyRunes)
		}
		if len(value) > maxExtensionValueBytes {
			return nil, fmt.Errorf("%w: extension values must not exceed %d bytes", ErrInvalidInput, maxExtensionValueBytes)
		}
		if credentialKey(key) {
			return nil, fmt.Errorf("%w: extension key %q names a credential", ErrInvalidInput, key)
		}
		if credentialValue(value) {
			return nil, fmt.Errorf("%w: extension value looks like a credential", ErrInvalidInput)
		}
		out[key] = value
	}
	return out, nil
}

func credentialKey(key string) bool {
	lower := strings.ToLower(key)
	return strings.Contains(lower, "key") ||
		strings.Contains(lower, "secret") ||
		strings.Contains(lower, "token") ||
		strings.Contains(lower, "password") ||
		strings.Contains(lower, "passwd") ||
		strings.Contains(lower, "credential")
}

func credentialValue(value string) bool {
	lower := strings.ToLower(strings.TrimSpace(value))
	return strings.HasPrefix(lower, "sk-") ||
		strings.HasPrefix(lower, "pk-") ||
		strings.HasPrefix(lower, "ghp_") ||
		strings.HasPrefix(lower, "gho_") ||
		strings.HasPrefix(lower, "github_pat_") ||
		strings.HasPrefix(lower, "xoxb-") ||
		strings.HasPrefix(lower, "xoxp-")
}

func cloneProvider(in ProviderSettings) ProviderSettings {
	if in.Temperature != nil {
		temperature := *in.Temperature
		in.Temperature = &temperature
	}
	if in.MaxTokens != nil {
		maxTokens := *in.MaxTokens
		in.MaxTokens = &maxTokens
	}
	return in
}

func cloneExtensions(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for key, value := range in {
		out[key] = value
	}
	return out
}

func cloneRevision(in revisionState) Revision {
	return Revision{
		Number:       in.Number,
		SystemPrompt: in.SystemPrompt,
		Provider:     cloneProvider(in.Provider),
		Tools:        in.Tools,
		Extensions:   cloneExtensions(in.Extensions),
		CreatedAt:    in.CreatedAt,
		Persona:      clonePersonaRef(in.Persona),
		Skills:       cloneSkillRefs(in.Skills),
		Workflow:     cloneWorkflow(in.Workflow),
		Secrets:      cloneSecretRefs(in.Secrets),
	}
}

func cloneConfiguration(in configurationState) Configuration {
	revisions := make([]Revision, len(in.Revisions))
	for i := range in.Revisions {
		revisions[i] = cloneRevision(in.Revisions[i])
	}
	return Configuration{
		ID:        in.ID,
		Name:      in.Name,
		CreatedAt: in.CreatedAt,
		Revisions: revisions,
	}
}
