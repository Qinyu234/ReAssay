package tape

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/id"
	"reassay/internal/alt/kernel/journal"
	"reassay/internal/alt/kernel/provider"
)

func (s *Service) Send(ctx context.Context, caller access.Caller, sessionID string, input SendInput) (Turn, error) {
	return s.SendWithExecutor(ctx, caller, sessionID, input, s.toolExecutor)
}

func (s *Service) SendWithExecutor(ctx context.Context, caller access.Caller, sessionID string, input SendInput, executor ToolExecutor) (Turn, error) {
	if err := ctx.Err(); err != nil {
		return Turn{}, err
	}
	if strings.TrimSpace(input.IdempotencyKey) == "" || utf8.RuneCountInString(input.IdempotencyKey) > 256 || input.Content == "" || len(input.Content) > maxContentBytes || input.ConfigurationRevision < 1 {
		return Turn{}, ErrInvalidInput
	}
	requestDigest := requestHash(sessionID, input.Content, input.ConfigurationID, input.ConfigurationRevision, input.WorkspaceID)
	keyDigest := keyHash(input.IdempotencyKey)
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Turn{}, err
	}
	current, exists := state.Sessions[sessionID]
	if !exists || !id.IsValid(sessionID, "ses") {
		return Turn{}, ErrNotFound
	}
	if !caller.Admin && !caller.CanSession(sessionID, access.Write) {
		return Turn{}, ErrForbidden
	}
	if current.Session.State == StateArchived || current.Session.State == StatePurged {
		return Turn{}, ErrArchived
	}
	if hasActiveTurn(current) {
		return Turn{}, ErrSendActive
	}
	if turnID, exists := current.Keys[keyDigest]; exists {
		turn := current.Turns[turnID]
		if turn.RequestHash != requestDigest {
			return Turn{}, ErrConflict
		}
		return cloneTurn(turn), nil
	}
	if err := s.validateReferences(ctx, caller, "", input.WorkspaceID); err != nil {
		return Turn{}, err
	}
	revision, err := s.configurations.ResolveRevision(ctx, caller, input.ConfigurationID, input.ConfigurationRevision)
	if err != nil {
		return Turn{}, err
	}
	turnID, err := id.New("turn")
	if err != nil {
		return Turn{}, err
	}
	userEventID, err := id.New("evt")
	if err != nil {
		return Turn{}, err
	}
	startedEventID, err := id.New("evt")
	if err != nil {
		return Turn{}, err
	}
	sentEventID, err := id.New("evt")
	if err != nil {
		return Turn{}, err
	}
	state, err = s.projection.CommitWith(ctx, func(projection tapeProjection) ([]journal.Event, tapeProjection, error) {
		current, exists := projection.Sessions[sessionID]
		if !exists {
			return nil, projection, ErrNotFound
		}
		if current.Session.State == StateArchived || current.Session.State == StatePurged {
			return nil, projection, ErrArchived
		}
		if hasActiveTurn(current) {
			return nil, projection, ErrSendActive
		}
		if existingID, exists := current.Keys[keyDigest]; exists {
			if current.Turns[existingID].RequestHash != requestDigest {
				return nil, projection, ErrConflict
			}
			return nil, projection, ErrConflict
		}
		if input.ExpectedSeq != current.Session.NextSeq-1 {
			return nil, projection, ErrStale
		}
		sequence := current.Session.NextSeq
		boundary := sequence + 1
		events := []journal.Event{
			{Kind: userMessageKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: eventPayload{ID: userEventID, Seq: sequence, TurnID: turnID, Content: input.Content}},
			{Kind: turnStartedKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: eventPayload{ID: startedEventID, Seq: sequence + 1, TurnID: turnID, KeyHash: keyDigest, RequestHash: requestDigest, BoundarySeq: boundary, ConfigurationID: input.ConfigurationID, ConfigurationRevision: input.ConfigurationRevision, WorkspaceID: input.WorkspaceID}},
			{Kind: turnSentKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: eventPayload{ID: sentEventID, Seq: boundary + 1, TurnID: turnID, Outcome: "handed_off"}},
		}
		return events, projection, nil
	})
	if err != nil {
		if errors.Is(err, ErrConflict) {
			latest, snapshotErr := s.projection.Snapshot(ctx)
			if snapshotErr == nil {
				latestSession := latest.Sessions[sessionID]
				if latestSession.Session.State == StateArchived || latestSession.Session.State == StatePurged {
					return Turn{}, ErrArchived
				}
				if hasActiveTurn(latestSession) {
					return Turn{}, ErrSendActive
				}
				if existingID, exists := latestSession.Keys[keyDigest]; exists && latestSession.Turns[existingID].RequestHash == requestDigest {
					return cloneTurn(latestSession.Turns[existingID]), nil
				}
			}
		}
		return Turn{}, err
	}
	turn := cloneTurn(state.Sessions[sessionID].Turns[turnID])
	messages := s.contextMessages(state.Sessions[sessionID], turn.BoundarySeq)
	system := strings.TrimSpace(revision.Persona + "\n\n" + revision.SystemPrompt)
	if len(revision.Skills) > 0 {
		system += "\n\nSkills: " + strings.Join(revision.Skills, ", ")
	}
	client, err := s.providers.New(revision.Provider)
	if err != nil {
		return s.finishTurn(ctx, sessionID, turnID, Failure{Stage: "handoff", Outcome: "not_sent", Code: "unavailable", Message: "the provider could not be initialized"})
	}
	request := provider.Request{Model: revision.Provider.Model, System: system, Messages: messages, Temperature: revision.Provider.Temperature, MaxTokens: revision.Provider.MaxTokens, Traceparent: Traceparent(ctx), IdempotencyKey: input.IdempotencyKey}
	if revision.Tools.AllowWorkspaceTools {
		request.Tools = []provider.Tool{{Name: "workspace.execute", Description: "Execute registered filesystem source in the authorized workspace.", Parameters: map[string]any{"type": "object", "properties": map[string]any{"source": map[string]any{"type": "string"}}, "required": []string{"source"}, "additionalProperties": false}}}
	}
	for round := 0; round <= revision.Tools.MaxToolRounds; round++ {
		response, err := client.Chat(ctx, request)
		if err != nil {
			return s.finishTurn(ctx, sessionID, turnID, providerFailure(err))
		}
		if err := s.recordReceived(ctx, sessionID, turnID); err != nil {
			if ctx.Err() != nil {
				return s.finishTurn(ctx, sessionID, turnID, Failure{Stage: "provider_response", Outcome: "delivery_unknown", Code: "cancelled", Message: "provider delivery is unknown after cancellation"})
			}
			return Turn{}, err
		}
		if len(response.ToolCalls) == 0 {
			if strings.TrimSpace(response.Content) == "" {
				return s.finishTurn(ctx, sessionID, turnID, Failure{Stage: "protocol", Outcome: "failed", Code: "protocol", Message: "the provider returned an empty response"})
			}
			turn, err := s.completeTurn(ctx, sessionID, turnID, response.Content)
			if err != nil && ctx.Err() != nil {
				return s.finishTurn(ctx, sessionID, turnID, Failure{Stage: "provider_response", Outcome: "delivery_unknown", Code: "cancelled", Message: "provider delivery is unknown after cancellation"})
			}
			return turn, err
		}
		if !revision.Tools.AllowWorkspaceTools || executor == nil || round >= revision.Tools.MaxToolRounds {
			return s.finishTurn(ctx, sessionID, turnID, Failure{Stage: "tool", Outcome: "failed", Code: "max_tool_rounds", Message: "the tool round limit was reached"})
		}
		if err := s.recordToolCalls(ctx, sessionID, turnID, response.ToolCalls); err != nil {
			if ctx.Err() != nil {
				return s.finishTurn(ctx, sessionID, turnID, Failure{Stage: "tool", Outcome: "delivery_unknown", Code: "cancelled", Message: "the turn ended after handoff with an unknown outcome"})
			}
			return Turn{}, err
		}
		request.Messages = append(request.Messages, provider.Message{Role: provider.RoleAssistant, ToolCalls: response.ToolCalls})
		for _, call := range response.ToolCalls {
			result, decision, executeErr := executor(ctx, caller, call)
			if executeErr != nil || decision.Outcome != access.OutcomeApplied {
				content := "tool execution was denied"
				if executeErr != nil {
					content = "tool execution failed"
				}
				if decision.Outcome == access.OutcomeHaltedByConflict {
					content = "tool execution was halted by a causal conflict"
				}
				if err := s.recordToolResult(ctx, sessionID, turnID, call.ID, content, result.OperationID); err != nil {
					if ctx.Err() != nil {
						return s.finishTurn(ctx, sessionID, turnID, Failure{Stage: "tool", Outcome: "delivery_unknown", Code: "cancelled", Message: "the turn ended after handoff with an unknown outcome"})
					}
					return Turn{}, err
				}
				request.Messages = append(request.Messages, provider.Message{Role: provider.RoleTool, ToolCallID: call.ID, Content: content})
				return s.finishTurn(ctx, sessionID, turnID, Failure{Stage: "tool", Outcome: "failed", Code: "tool_failed", Message: "a workspace tool did not complete"})
			}
			if len(result.Content) > maxContentBytes {
				result.Content = result.Content[:maxContentBytes]
			}
			if strings.TrimSpace(result.Content) == "" {
				result.Content = "tool completed"
			}
			if err := s.recordToolResult(ctx, sessionID, turnID, call.ID, result.Content, result.OperationID); err != nil {
				if ctx.Err() != nil {
					return s.finishTurn(ctx, sessionID, turnID, Failure{Stage: "tool", Outcome: "delivery_unknown", Code: "cancelled", Message: "the turn ended after handoff with an unknown outcome"})
				}
				return Turn{}, err
			}
			request.Messages = append(request.Messages, provider.Message{Role: provider.RoleTool, ToolCallID: call.ID, Content: result.Content})
		}
		request.IdempotencyKey = turnID
	}
	return s.finishTurn(ctx, sessionID, turnID, Failure{Stage: "tool", Outcome: "failed", Code: "max_tool_rounds", Message: "the tool round limit was reached"})
}

func (s *Service) contextMessages(current *tapeState, boundary uint64) []provider.Message {
	messages := make([]provider.Message, 0)
	for _, event := range current.Events {
		if event.Seq > boundary {
			continue
		}
		var payload eventPayload
		if json.Unmarshal(event.Payload, &payload) != nil {
			continue
		}
		switch event.Kind {
		case userMessageKind:
			messages = append(messages, provider.Message{Role: provider.RoleUser, Content: payload.Content})
		case assistantMessageKind:
			messages = append(messages, provider.Message{Role: provider.RoleAssistant, Content: payload.Content})
		case noteKind, contextKind:
			messages = append(messages, provider.Message{Role: provider.RoleUser, Content: payload.Content})
		case toolResultKind:
			messages = append(messages, provider.Message{Role: provider.RoleTool, ToolCallID: payload.ToolCallID, Content: payload.Content})
		}
	}
	return messages
}

func (s *Service) recordReceived(ctx context.Context, sessionID, turnID string) error {
	eventID, _ := id.New("evt")
	_, err := s.projection.CommitWith(ctx, func(projection tapeProjection) ([]journal.Event, tapeProjection, error) {
		current, exists := projection.Sessions[sessionID]
		if !exists {
			return nil, projection, ErrNotFound
		}
		if _, exists := current.Turns[turnID]; !exists {
			return nil, projection, ErrNotFound
		}
		payload := eventPayload{ID: eventID, Seq: current.Session.NextSeq, TurnID: turnID, Outcome: "received"}
		return []journal.Event{{Kind: turnReceivedKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: payload}}, projection, nil
	})
	return err
}

func (s *Service) completeTurn(ctx context.Context, sessionID, turnID, content string) (Turn, error) {
	if len(content) > maxContentBytes {
		content = content[:maxContentBytes]
	}
	assistantID, _ := id.New("evt")
	respondedID, _ := id.New("evt")
	state, err := s.projection.CommitWith(ctx, func(projection tapeProjection) ([]journal.Event, tapeProjection, error) {
		current, exists := projection.Sessions[sessionID]
		if !exists {
			return nil, projection, ErrNotFound
		}
		turn, exists := current.Turns[turnID]
		if !exists || turn.Status != StatusRunning {
			return nil, projection, ErrConflict
		}
		sequence := current.Session.NextSeq
		events := []journal.Event{
			{Kind: assistantMessageKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: eventPayload{ID: assistantID, Seq: sequence, TurnID: turnID, Content: content}},
			{Kind: turnRespondedKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: eventPayload{ID: respondedID, Seq: sequence + 1, TurnID: turnID, Outcome: "responded"}},
		}
		return events, projection, nil
	})
	if err != nil {
		return Turn{}, err
	}
	return cloneTurn(state.Sessions[sessionID].Turns[turnID]), nil
}

func (s *Service) finishTurn(ctx context.Context, sessionID, turnID string, failure Failure) (Turn, error) {
	eventID, _ := id.New("evt")
	journalContext := context.WithoutCancel(ctx)
	state, err := s.projection.CommitWith(journalContext, func(projection tapeProjection) ([]journal.Event, tapeProjection, error) {
		current, exists := projection.Sessions[sessionID]
		if !exists {
			return nil, projection, ErrNotFound
		}
		turn, exists := current.Turns[turnID]
		if !exists {
			return nil, projection, ErrNotFound
		}
		if turn.Status != StatusRunning {
			return nil, projection, ErrConflict
		}
		if failure.Message == "" || len(failure.Message) > 4096 {
			failure.Message = "the provider outcome could not be confirmed"
		}
		payload := eventPayload{ID: eventID, Seq: current.Session.NextSeq, TurnID: turnID, Stage: failure.Stage, Outcome: failure.Outcome, Code: failure.Code, Message: failure.Message}
		return []journal.Event{{Kind: turnFailedKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: payload}}, projection, nil
	})
	if err != nil {
		return Turn{}, err
	}
	return cloneTurn(state.Sessions[sessionID].Turns[turnID]), nil
}

func (s *Service) recordToolCalls(ctx context.Context, sessionID, turnID string, calls []provider.ToolCall) error {
	ids := make([]string, len(calls))
	for index := range calls {
		ids[index], _ = id.New("evt")
		if len(calls[index].Arguments) > 256<<10 {
			return ErrInvalidInput
		}
	}
	_, err := s.projection.CommitWith(ctx, func(projection tapeProjection) ([]journal.Event, tapeProjection, error) {
		current, exists := projection.Sessions[sessionID]
		if !exists {
			return nil, projection, ErrNotFound
		}
		if _, exists := current.Turns[turnID]; !exists {
			return nil, projection, ErrNotFound
		}
		events := make([]journal.Event, len(calls))
		for index, call := range calls {
			if call.ID == "" || call.Name == "" {
				return nil, projection, ErrInvalidInput
			}
			events[index] = journal.Event{Kind: toolCallKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: eventPayload{ID: ids[index], Seq: current.Session.NextSeq + uint64(index), TurnID: turnID, ToolCallID: call.ID, Name: call.Name, Arguments: call.Arguments}}
		}
		return events, projection, nil
	})
	return err
}

func (s *Service) recordToolResult(ctx context.Context, sessionID, turnID, callID, content, operationID string) error {
	eventID, _ := id.New("evt")
	_, err := s.projection.CommitWith(ctx, func(projection tapeProjection) ([]journal.Event, tapeProjection, error) {
		current, exists := projection.Sessions[sessionID]
		if !exists {
			return nil, projection, ErrNotFound
		}
		if _, exists := current.Turns[turnID]; !exists {
			return nil, projection, ErrNotFound
		}
		payload := eventPayload{ID: eventID, Seq: current.Session.NextSeq, TurnID: turnID, ToolCallID: callID, Content: content, OperationID: operationID}
		events := []journal.Event{{Kind: toolResultKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: payload}}
		if operationID != "" {
			operationEventID, _ := id.New("evt")
			events = append(events, journal.Event{Kind: workspaceOperationKind, AggregateType: sessionAggregate, AggregateID: sessionID, Payload: eventPayload{ID: operationEventID, Seq: current.Session.NextSeq + 1, TurnID: turnID, OperationID: operationID, Content: "workspace operation recorded"}})
		}
		return events, projection, nil
	})
	return err
}

func providerFailure(err error) Failure {
	var providerError *provider.Error
	if errors.As(err, &providerError) {
		switch providerError.Kind {
		case provider.NotSent:
			return Failure{Stage: "handoff", Outcome: "not_sent", Code: "not_sent", Message: "the provider request was not sent"}
		case provider.Rejected:
			return Failure{Stage: "delivery", Outcome: "failed", Code: "rejected", Message: "the provider rejected the request"}
		case provider.Timeout:
			return Failure{Stage: "provider_response", Outcome: "delivery_unknown", Code: "timeout", Message: "provider delivery is unknown after handoff"}
		case provider.Unavailable:
			return Failure{Stage: "delivery", Outcome: "delivery_unknown", Code: "unavailable", Message: "provider delivery is unknown after handoff"}
		default:
			return Failure{Stage: "protocol", Outcome: "failed", Code: "protocol", Message: "the provider response was invalid"}
		}
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return Failure{Stage: "provider_response", Outcome: "delivery_unknown", Code: "cancelled", Message: "provider delivery is unknown after cancellation"}
	}
	return Failure{Stage: "protocol", Outcome: "failed", Code: "protocol", Message: "the provider request failed"}
}

func ValidateToolArguments(arguments string) (string, error) {
	var input struct {
		Source string `json:"source"`
	}
	decoder := json.NewDecoder(strings.NewReader(arguments))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil || strings.TrimSpace(input.Source) == "" {
		return "", fmt.Errorf("invalid tool arguments")
	}
	return input.Source, nil
}
