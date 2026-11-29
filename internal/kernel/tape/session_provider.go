package tape

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"reassay/internal/kernel/configuration"
	"reassay/internal/kernel/provider"
)

const (
	messageNotSent     = "the provider request was not sent"
	messageTimeout     = "the provider request timed out after handoff"
	messageRejected    = "the provider rejected the request"
	messageUnavailable = "the provider is unavailable"
	messageProtocol    = "the provider response could not be interpreted"
	messageCancelled   = "the send was cancelled"
	messageUnknown     = "the provider outcome is unknown"
	messageForbidden   = "authorization changed during the send"
	messageInvalidTool = "the provider requested an unsupported tool or invalid arguments"
	messageToolLimit   = "the tool round limit was exceeded"
	messageToolFailed  = "the workspace tool failed"
)

type failurePlan struct {
	failure Failure
	status  Status
}

func planProviderFailure(err error) failurePlan {
	var providerError *provider.Error
	if errors.As(err, &providerError) {
		switch providerError.Kind {
		case provider.NotSent:
			return newFailurePlan(stageHandoff, outcomeNotSent, codeNotSent, messageNotSent, StatusFailed)
		case provider.Timeout:
			return newFailurePlan(stageDelivery, outcomeDeliveryUnknown, codeTimeout, messageTimeout, StatusDeliveryUnknown)
		case provider.Rejected:
			return newFailurePlan(stageDelivery, outcomeReceived, codeRejected, messageRejected, StatusFailed)
		case provider.Unavailable:
			return newFailurePlan(stageDelivery, outcomeReceived, codeUnavailable, messageUnavailable, StatusFailed)
		case provider.Protocol:
			return newFailurePlan(stageProviderResponse, outcomeReceived, codeProtocol, messageProtocol, StatusFailed)
		}
	}
	if isCancellation(err) {
		return planCancelled()
	}
	return newFailurePlan(stageDelivery, outcomeDeliveryUnknown, codeUnavailable, messageUnknown, StatusDeliveryUnknown)
}

func planCancelled() failurePlan {
	return newFailurePlan(stageCancelled, outcomeFailed, codeCancelled, messageCancelled, StatusFailed)
}

func planFailure(err error) failurePlan {
	if isCancellation(err) {
		return planCancelled()
	}
	switch {
	case errors.Is(err, ErrForbidden):
		return newFailurePlan(stageValidation, outcomeFailed, codeForbidden, messageForbidden, StatusFailed)
	case errors.Is(err, ErrArchived):
		return newFailurePlan(stageValidation, outcomeFailed, codeArchived, "the session is archived", StatusFailed)
	case errors.Is(err, ErrNotFound):
		return newFailurePlan(stageValidation, outcomeFailed, codeNotFound, "a required resource is unavailable", StatusFailed)
	default:
		return newFailurePlan(stageValidation, outcomeFailed, codeValidation, "the send could not be authorized", StatusFailed)
	}
}

func newFailurePlan(stage, outcome, code, message string, status Status) failurePlan {
	return failurePlan{
		failure: Failure{Stage: stage, Outcome: outcome, Code: code, Message: message},
		status:  status,
	}
}

func isCancellation(err error) bool {
	return errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded)
}

func (s *Service) callProvider(ctx context.Context, journalCtx context.Context, sessionID, turnID string, settings configuration.ProviderSettings, request provider.Request) (provider.Response, error) {
	client, err := s.providers.New(settings)
	if err != nil {
		return provider.Response{}, err
	}
	response, chatErr := client.Chat(ctx, request)
	if chatErr != nil {
		return provider.Response{}, chatErr
	}
	if _, err := s.appendSessionEvent(journalCtx, sessionID, turnReceivedKind, turnID, nil); err != nil {
		return provider.Response{}, err
	}
	return response, nil
}

func boundAssistantContent(content string) string {
	if content == "" || strings.TrimSpace(content) == "" {
		return ""
	}
	if len(content) <= maxContentBytes {
		return content
	}
	limit := maxContentBytes
	for limit > 0 && !utf8.RuneStart(content[limit]) {
		limit--
	}
	truncated := content[:limit]
	if strings.TrimSpace(truncated) == "" {
		return ""
	}
	return truncated
}

func (s *Service) recordAssistant(ctx context.Context, sessionID, turnID, content string) error {
	_, err := s.appendSessionEvent(ctx, sessionID, assistantMessageKind, turnID, func(p *eventPayload, _ uint64) {
		p.Content = &content
	})
	return err
}

func (s *Service) recordResponded(ctx context.Context, sessionID, turnID string) (Turn, error) {
	outcome := outcomeResponded
	_, err := s.appendSessionEvent(ctx, sessionID, turnRespondedKind, turnID, func(p *eventPayload, _ uint64) {
		p.Outcome = &outcome
	})
	if err != nil {
		return Turn{}, err
	}
	return s.turnCopy(turnID)
}

func (s *Service) recordFailure(ctx context.Context, sessionID, turnID string, plan failurePlan) (Turn, error) {
	stage := plan.failure.Stage
	outcome := plan.failure.Outcome
	code := plan.failure.Code
	message := plan.failure.Message
	_, err := s.appendSessionEvent(ctx, sessionID, turnFailedKind, turnID, func(p *eventPayload, _ uint64) {
		p.Stage = &stage
		p.Outcome = &outcome
		p.Code = &code
		p.Message = &message
	})
	if err != nil {
		return Turn{}, fmt.Errorf("session: append turn.failed: %w", err)
	}
	return s.turnCopy(turnID)
}

func (s *Service) turnCopy(turnID string) (Turn, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	state, ok := s.turns[turnID]
	if !ok {
		return Turn{}, fmt.Errorf("%w: turn %s", ErrNotFound, turnID)
	}
	return cloneTurn(state.turn), nil
}
