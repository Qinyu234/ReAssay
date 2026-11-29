package configuration

import (
	"context"
	"encoding/json"
	"fmt"

	"reassay/internal/kernel/clock"
	"reassay/internal/kernel/id"
	"reassay/internal/kernel/journal"
)

type providerPayload struct {
	Provider    *string  `json:"provider"`
	BaseURL     *string  `json:"base_url"`
	Model       *string  `json:"model"`
	APIKeyEnv   *string  `json:"api_key_env"`
	Temperature *float64 `json:"temperature"`
	MaxTokens   *int     `json:"max_tokens"`
}

type toolsPayload struct {
	AllowWorkspaceTools *bool `json:"allow_workspace_tools"`
	MaxToolRounds       *int  `json:"max_tool_rounds"`
}

type revisionPayload struct {
	Number       *int               `json:"number"`
	SystemPrompt *string            `json:"system_prompt"`
	Provider     *providerPayload   `json:"provider"`
	Tools        *toolsPayload      `json:"tools"`
	Extensions   *map[string]string `json:"extensions"`
	Persona      *PersonaRef        `json:"persona,omitempty"`
	Skills       []SkillRef         `json:"skills,omitempty"`
	Workflow     *Workflow          `json:"workflow,omitempty"`
	Secrets      []SecretRef        `json:"secrets,omitempty"`
}

type configurationEventPayload struct {
	Name     *string         `json:"name,omitempty"`
	Revision revisionPayload `json:"revision"`
}

func (s *Service) reloadLocked(ctx context.Context) error {
	records, err := s.st.Read(ctx, journal.Filter{AggregateType: configurationAggregate})
	if err != nil {
		return fmt.Errorf("configuration: read journal: %w", err)
	}
	configurations := make(map[string]*configurationState, len(s.configurations))
	var order []string
	for _, record := range records {
		if err := applyRecord(configurations, &order, record); err != nil {
			return err
		}
	}
	s.configurations = configurations
	s.order = order
	return nil
}

func applyRecord(configurations map[string]*configurationState, order *[]string, record journal.Record) error {
	if record.AggregateType != configurationAggregate {
		return corruptRecord(record, "unexpected aggregate type %q", record.AggregateType)
	}
	if !id.IsValid(record.AggregateID, configurationIDPrefix) {
		return corruptRecord(record, "invalid configuration ID %q", record.AggregateID)
	}
	switch record.Kind {
	case createdKind:
		return applyCreated(configurations, order, record)
	case revisionAddedKind:
		return applyRevisionAdded(configurations, record)
	default:
		return corruptRecord(record, "unknown configuration event %q", record.Kind)
	}
}

func applyCreated(configurations map[string]*configurationState, order *[]string, record journal.Record) error {
	if _, exists := configurations[record.AggregateID]; exists {
		return corruptRecord(record, "duplicate configuration ID")
	}
	var payload configurationEventPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.Name == nil || !validName(*payload.Name) {
		return corruptRecord(record, "configuration.created requires a valid name")
	}
	revision, err := revisionFromPayload(payload.Revision, 1, record.Timestamp)
	if err != nil {
		return corruptRecord(record, "%v", err)
	}
	state := &configurationState{
		ID:        record.AggregateID,
		Name:      *payload.Name,
		CreatedAt: record.Timestamp,
		Revisions: []revisionState{revision},
	}
	configurations[state.ID] = state
	*order = append(*order, state.ID)
	return nil
}

func applyRevisionAdded(configurations map[string]*configurationState, record journal.Record) error {
	var payload configurationEventPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	state, ok := configurations[record.AggregateID]
	if !ok {
		return corruptRecord(record, "configuration.revision_added before configuration.created")
	}
	expected := len(state.Revisions) + 1
	revision, err := revisionFromPayload(payload.Revision, expected, record.Timestamp)
	if err != nil {
		return corruptRecord(record, "%v", err)
	}
	state.Revisions = append(state.Revisions, revision)
	return nil
}

func decodePayload(record journal.Record, target any) error {
	if len(record.Payload) == 0 {
		return corruptRecord(record, "empty payload")
	}
	if err := json.Unmarshal(record.Payload, target); err != nil {
		return corruptRecord(record, "invalid payload: %v", err)
	}
	return nil
}

func encodeRevision(number int, in RevisionInput) revisionPayload {
	payload := revisionPayload{
		Number:   &number,
		Provider: encodeProvider(in.Provider),
		Tools:    encodeTools(in.Tools),
		Persona:  clonePersonaRef(in.Persona),
		Skills:   cloneSkillRefs(in.Skills),
		Workflow: cloneWorkflow(in.Workflow),
		Secrets:  cloneSecretRefs(in.Secrets),
	}
	if in.SystemPrompt != "" {
		payload.SystemPrompt = &in.SystemPrompt
	}
	if len(in.Extensions) > 0 {
		extensions := cloneExtensions(in.Extensions)
		payload.Extensions = &extensions
	}
	return payload
}

func clonePersonaRef(in *PersonaRef) *PersonaRef {
	if in == nil {
		return nil
	}
	out := *in
	return &out
}

func cloneSkillRefs(in []SkillRef) []SkillRef {
	if len(in) == 0 {
		return nil
	}
	return append([]SkillRef(nil), in...)
}

func cloneSecretRefs(in []SecretRef) []SecretRef {
	if len(in) == 0 {
		return nil
	}
	return append([]SecretRef(nil), in...)
}

func cloneWorkflow(in *Workflow) *Workflow {
	if in == nil {
		return nil
	}
	out := &Workflow{Nodes: make([]WorkflowNode, len(in.Nodes))}
	for i, node := range in.Nodes {
		out.Nodes[i] = node
		out.Nodes[i].DependsOn = append([]string(nil), node.DependsOn...)
	}
	return out
}

func encodeProvider(in ProviderSettings) *providerPayload {
	payload := &providerPayload{
		Provider: &in.Provider,
		Model:    &in.Model,
	}
	if in.BaseURL != "" {
		payload.BaseURL = &in.BaseURL
	}
	if in.APIKeyEnv != "" {
		payload.APIKeyEnv = &in.APIKeyEnv
	}
	if in.Temperature != nil {
		temperature := *in.Temperature
		payload.Temperature = &temperature
	}
	if in.MaxTokens != nil {
		maxTokens := *in.MaxTokens
		payload.MaxTokens = &maxTokens
	}
	return payload
}

func encodeTools(in ToolPolicy) *toolsPayload {
	allowed := in.AllowWorkspaceTools
	rounds := in.MaxToolRounds
	return &toolsPayload{
		AllowWorkspaceTools: &allowed,
		MaxToolRounds:       &rounds,
	}
}

func revisionFromPayload(payload revisionPayload, expected int, createdAt clock.Timestamp) (revisionState, error) {
	if payload.Number == nil || *payload.Number != expected {
		return revisionState{}, fmt.Errorf("%w: expected revision %d", journal.ErrCorrupt, expected)
	}
	if payload.Provider == nil || payload.Provider.Provider == nil || payload.Tools == nil || payload.Tools.AllowWorkspaceTools == nil || payload.Tools.MaxToolRounds == nil {
		return revisionState{}, fmt.Errorf("%w: revision requires complete provider and tools settings", journal.ErrCorrupt)
	}

	var in RevisionInput
	if payload.SystemPrompt != nil {
		in.SystemPrompt = *payload.SystemPrompt
	}
	if payload.Provider.BaseURL != nil {
		in.Provider.BaseURL = *payload.Provider.BaseURL
	}
	if payload.Provider.Model != nil {
		in.Provider.Model = *payload.Provider.Model
	}
	if payload.Provider.APIKeyEnv != nil {
		in.Provider.APIKeyEnv = *payload.Provider.APIKeyEnv
	}
	if payload.Provider.Temperature != nil {
		temperature := *payload.Provider.Temperature
		in.Provider.Temperature = &temperature
	}
	if payload.Provider.MaxTokens != nil {
		maxTokens := *payload.Provider.MaxTokens
		in.Provider.MaxTokens = &maxTokens
	}
	in.Provider.Provider = *payload.Provider.Provider
	in.Tools.AllowWorkspaceTools = *payload.Tools.AllowWorkspaceTools
	in.Tools.MaxToolRounds = *payload.Tools.MaxToolRounds
	if payload.Extensions != nil {
		in.Extensions = *payload.Extensions
	}
	in.Persona = clonePersonaRef(payload.Persona)
	in.Skills = cloneSkillRefs(payload.Skills)
	in.Workflow = cloneWorkflow(payload.Workflow)
	in.Secrets = cloneSecretRefs(payload.Secrets)

	clean, err := validateRevisionInput(in)
	if err != nil {
		return revisionState{}, fmt.Errorf("%w: invalid revision: %v", journal.ErrCorrupt, err)
	}
	return revisionState{
		Number:       expected,
		SystemPrompt: clean.SystemPrompt,
		Provider:     cloneProvider(clean.Provider),
		Tools:        clean.Tools,
		Extensions:   cloneExtensions(clean.Extensions),
		CreatedAt:    createdAt,
		Persona:      clonePersonaRef(clean.Persona),
		Skills:       cloneSkillRefs(clean.Skills),
		Workflow:     cloneWorkflow(clean.Workflow),
		Secrets:      cloneSecretRefs(clean.Secrets),
	}, nil
}

func corruptRecord(record journal.Record, format string, args ...any) error {
	return fmt.Errorf("%w: record %d (%s): %s", journal.ErrCorrupt, record.Seq, record.Kind, fmt.Sprintf(format, args...))
}
