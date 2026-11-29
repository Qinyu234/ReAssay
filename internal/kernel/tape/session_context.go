package tape

import (
	"context"
	"encoding/json"
	"fmt"

	"reassay/internal/kernel/configuration"
	"reassay/internal/kernel/provider"
)

func (s *Service) snapshot(ctx context.Context, sessionID string, boundary uint64) ([]Event, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.sessions[sessionID]
	if !ok {
		return nil, fmt.Errorf("%w: session %s", ErrNotFound, sessionID)
	}
	events := make([]Event, 0, len(state.events))
	for _, event := range state.events {
		if event.Seq > boundary {
			break
		}
		events = append(events, cloneEvent(event))
	}
	return events, nil
}

func buildProviderRequest(events []Event, revision configuration.Revision, workspaceID string) provider.Request {
	request := provider.Request{
		Model:       revision.Provider.Model,
		System:      revision.SystemPrompt,
		Messages:    contextMessages(events),
		Temperature: clonePointer(revision.Provider.Temperature),
		MaxTokens:   clonePointer(revision.Provider.MaxTokens),
	}
	if revision.Tools.AllowWorkspaceTools && workspaceID != "" {
		request.Tools = []provider.Tool{workspaceExecDefinition()}
	}
	return request
}

func contextMessages(events []Event) []provider.Message {
	messages := make([]provider.Message, 0, len(events))
	for _, event := range events {
		var payload eventPayload
		if len(event.Payload) == 0 || json.Unmarshal(event.Payload, &payload) != nil {
			continue
		}
		switch event.Kind {
		case userMessageKind:
			if payload.Content != nil {
				messages = append(messages, provider.Message{Role: provider.RoleUser, Content: *payload.Content})
			}
		case assistantMessageKind:
			if payload.Content != nil {
				messages = append(messages, provider.Message{Role: provider.RoleAssistant, Content: *payload.Content})
			}
		case toolResultKind:
			if payload.Content != nil {
				messages = append(messages, provider.Message{
					Role:       provider.RoleTool,
					Content:    *payload.Content,
					ToolCallID: valueOrEmpty(payload.ToolCallID),
				})
			}
		}
	}
	return messages
}

func workspaceExecDefinition() provider.Tool {
	return provider.Tool{
		Name:        workspaceExecToolName,
		Description: "Execute one restricted ReAssay filesystem command source in the selected Workspace.",
		Parameters: map[string]any{
			"type": "object",
			"properties": map[string]any{
				"source": map[string]any{"type": "string"},
			},
			"required":             []any{"source"},
			"additionalProperties": false,
		},
	}
}

func clonePointer[T any](value *T) *T {
	if value == nil {
		return nil
	}
	clone := *value
	return &clone
}
