package configuration

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/id"
	"reassay/internal/alt/kernel/journal"
)

const (
	configurationAggregate = "configuration"
	createdKind            = "configuration.created"
	revisionAddedKind      = "configuration.revision_added"
)

type Service struct {
	store           *journal.Store
	projection      *journal.Projection[configurationProjection]
	secretValidator func(context.Context, access.Caller, ProviderSettings) error
}

func New(store *journal.Store) (*Service, error) {
	if store == nil {
		return nil, errors.New("configuration: store is required")
	}
	projection, err := journal.NewProjection(store, configurationProjection{Configurations: make(map[string]Configuration)}, reduceConfiguration)
	if err != nil {
		return nil, err
	}
	return &Service{store: store, projection: projection}, nil
}

func (s *Service) SetSecretValidator(validator func(context.Context, access.Caller, ProviderSettings) error) {
	s.secretValidator = validator
}

func (s *Service) Create(ctx context.Context, caller access.Caller, name string, initial RevisionInput) (Configuration, error) {
	if err := ctx.Err(); err != nil {
		return Configuration{}, err
	}
	if access.Evaluate(caller, "configuration", "*", access.VerbWrite, "") != nil {
		return Configuration{}, ErrForbidden
	}
	cleanName := strings.TrimSpace(name)
	if cleanName == "" || utf8.RuneCountInString(cleanName) > maxNameRunes {
		return Configuration{}, ErrInvalidInput
	}
	revision, err := ValidateRevisionInput(initial)
	if err != nil {
		return Configuration{}, err
	}
	if err := s.validateSecret(ctx, caller, revision.Provider); err != nil {
		return Configuration{}, err
	}
	configurationID, err := id.New("cfg")
	if err != nil {
		return Configuration{}, err
	}
	state, err := s.projection.Commit(ctx, []journal.Event{{Kind: createdKind, AggregateType: configurationAggregate, AggregateID: configurationID, Payload: createdPayload{Name: cleanName, Revision: revision}}}, func(state configurationProjection) configurationProjection {
		next := cloneProjection(state)
		return next
	})
	if err != nil {
		return Configuration{}, err
	}
	return cloneConfiguration(state.Configurations[configurationID]), nil
}

func (s *Service) Get(ctx context.Context, caller access.Caller, configurationID string) (Configuration, error) {
	if err := ctx.Err(); err != nil {
		return Configuration{}, err
	}
	if !id.IsValid(configurationID, "cfg") {
		return Configuration{}, ErrNotFound
	}
	if access.Evaluate(caller, "configuration", configurationID, access.VerbRead, "") != nil {
		return Configuration{}, ErrForbidden
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Configuration{}, err
	}
	configuration, exists := state.Configurations[configurationID]
	if !exists {
		return Configuration{}, ErrNotFound
	}
	return cloneConfiguration(configuration), nil
}

func (s *Service) List(ctx context.Context, caller access.Caller) ([]Configuration, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if access.Evaluate(caller, "configuration", "*", access.VerbRead, "") != nil {
		return nil, ErrForbidden
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Configuration, 0, len(state.Order))
	for _, configurationID := range state.Order {
		items = append(items, cloneConfiguration(state.Configurations[configurationID]))
	}
	return items, nil
}

func (s *Service) AddRevision(ctx context.Context, caller access.Caller, configurationID string, input RevisionInput) (Configuration, error) {
	if err := ctx.Err(); err != nil {
		return Configuration{}, err
	}
	if !id.IsValid(configurationID, "cfg") {
		return Configuration{}, ErrNotFound
	}
	if access.Evaluate(caller, "configuration", configurationID, access.VerbWrite, "") != nil {
		return Configuration{}, ErrForbidden
	}
	revision, err := ValidateRevisionInput(input)
	if err != nil {
		return Configuration{}, err
	}
	if err := s.validateSecret(ctx, caller, revision.Provider); err != nil {
		return Configuration{}, err
	}
	current, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Configuration{}, err
	}
	if _, exists := current.Configurations[configurationID]; !exists {
		return Configuration{}, ErrNotFound
	}
	state, err := s.projection.Commit(ctx, []journal.Event{{Kind: revisionAddedKind, AggregateType: configurationAggregate, AggregateID: configurationID, Payload: revisionPayload{Revision: revision}}}, func(state configurationProjection) configurationProjection {
		return cloneProjection(state)
	})
	if err != nil {
		if errors.Is(err, journal.ErrCorrupt) {
			return Configuration{}, ErrNotFound
		}
		return Configuration{}, err
	}
	configuration, exists := state.Configurations[configurationID]
	if !exists {
		return Configuration{}, ErrNotFound
	}
	return cloneConfiguration(configuration), nil
}

func (s *Service) ResolveRevision(ctx context.Context, caller access.Caller, configurationID string, number int) (Revision, error) {
	configuration, err := s.Get(ctx, caller, configurationID)
	if err != nil {
		return Revision{}, err
	}
	if number < 1 || number > len(configuration.Revisions) {
		return Revision{}, ErrNotFound
	}
	return cloneRevision(configuration.Revisions[number-1]), nil
}

func (s *Service) validateSecret(ctx context.Context, caller access.Caller, provider ProviderSettings) error {
	if provider.SecretRef.Name == "" || s.secretValidator == nil {
		return nil
	}
	return s.secretValidator(ctx, caller, provider)
}

func reduceConfiguration(state configurationProjection, record journal.Record) (configurationProjection, error) {
	if record.AggregateType != configurationAggregate {
		return state, nil
	}
	if !id.IsValid(record.AggregateID, "cfg") {
		return state, invalidProjection()
	}
	next := cloneProjection(state)
	switch record.Kind {
	case createdKind:
		if _, exists := next.Configurations[record.AggregateID]; exists {
			return state, invalidProjection()
		}
		var payload createdPayload
		if err := decodePayload(record.Payload, &payload); err != nil {
			return state, invalidProjection()
		}
		name := strings.TrimSpace(payload.Name)
		if name == "" || utf8.RuneCountInString(name) > maxNameRunes {
			return state, invalidProjection()
		}
		revision, err := ValidateRevisionInput(payload.Revision)
		if err != nil {
			return state, invalidProjection()
		}
		configuration := Configuration{ID: record.AggregateID, Name: name, CreatedAt: record.Timestamp, Revisions: []Revision{{Number: 1, Persona: revision.Persona, Skills: revision.Skills, SystemPrompt: revision.SystemPrompt, Provider: revision.Provider, Tools: revision.Tools, Workflow: revision.Workflow, Extensions: revision.Extensions, CreatedAt: record.Timestamp}}}
		next.Configurations[record.AggregateID] = configuration
		next.Order = append(next.Order, record.AggregateID)
	case revisionAddedKind:
		configuration, exists := next.Configurations[record.AggregateID]
		if !exists || len(configuration.Revisions) >= 100000 {
			return state, invalidProjection()
		}
		var payload revisionPayload
		if err := decodePayload(record.Payload, &payload); err != nil {
			return state, invalidProjection()
		}
		revision, err := ValidateRevisionInput(payload.Revision)
		if err != nil {
			return state, invalidProjection()
		}
		configuration.Revisions = append(configuration.Revisions, Revision{Number: len(configuration.Revisions) + 1, Persona: revision.Persona, Skills: revision.Skills, SystemPrompt: revision.SystemPrompt, Provider: revision.Provider, Tools: revision.Tools, Workflow: revision.Workflow, Extensions: revision.Extensions, CreatedAt: record.Timestamp})
		next.Configurations[record.AggregateID] = configuration
	default:
		return state, invalidProjection()
	}
	return next, nil
}

func decodePayload(payload []byte, target any) error {
	decoder, err := newStrictDecoder(payload)
	if err != nil {
		return err
	}
	return decoder.Decode(target)
}

func cloneProjection(state configurationProjection) configurationProjection {
	next := configurationProjection{Configurations: make(map[string]Configuration, len(state.Configurations)), Order: append([]string(nil), state.Order...)}
	for key, configuration := range state.Configurations {
		next.Configurations[key] = cloneConfiguration(configuration)
	}
	return next
}

func cloneConfiguration(configuration Configuration) Configuration {
	revisions := configuration.Revisions
	configuration.Revisions = make([]Revision, len(revisions))
	for index := range revisions {
		configuration.Revisions[index] = cloneRevision(revisions[index])
	}
	return configuration
}

func cloneRevision(revision Revision) Revision {
	revision.Skills = append([]string(nil), revision.Skills...)
	revision.Extensions = cloneMap(revision.Extensions)
	revision.Tools.RegisteredAtoms = append([]string(nil), revision.Tools.RegisteredAtoms...)
	revision.Tools.RegisteredGrammars = append([]string(nil), revision.Tools.RegisteredGrammars...)
	revision.Workflow.Nodes = append([]WorkflowNode(nil), revision.Workflow.Nodes...)
	for index := range revision.Workflow.Nodes {
		revision.Workflow.Nodes[index].DependsOn = append([]string(nil), revision.Workflow.Nodes[index].DependsOn...)
	}
	if revision.Provider.Temperature != nil {
		value := *revision.Provider.Temperature
		revision.Provider.Temperature = &value
	}
	if revision.Provider.MaxTokens != nil {
		value := *revision.Provider.MaxTokens
		revision.Provider.MaxTokens = &value
	}
	return revision
}

func cloneMap(source map[string]string) map[string]string {
	if source == nil {
		return nil
	}
	output := make(map[string]string, len(source))
	for key, value := range source {
		output[key] = value
	}
	return output
}
