package tape

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/id"
	"reassay/internal/kernel/provider"
	"reassay/internal/user/workspace"
)

const workspaceExecToolName = "workspace_exec"

func parseToolArguments(raw string) (string, error) {
	if len(raw) > maxToolArgumentsBytes {
		return "", errors.New("arguments exceed the size limit")
	}
	decoder := json.NewDecoder(strings.NewReader(raw))
	token, err := decoder.Token()
	if err != nil || token != json.Delim('{') {
		return "", errors.New("arguments must be an object")
	}
	var source string
	seen := false
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return "", err
		}
		key, ok := keyToken.(string)
		if !ok || key != "source" || seen {
			return "", errors.New("arguments contain an unexpected field")
		}
		seen = true
		if err := decoder.Decode(&source); err != nil {
			return "", err
		}
	}
	if _, err := decoder.Token(); err != nil {
		return "", err
	}
	var trailing any
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return "", errors.New("arguments contain trailing data")
	}
	if !seen || source == "" || strings.TrimSpace(source) == "" {
		return "", errors.New("source must be a nonempty string")
	}
	if len(source) > maxToolSourceBytes {
		return "", errors.New("source exceeds the size limit")
	}
	return source, nil
}

func workspaceFailureCode(err error) string {
	switch {
	case err == nil:
		return "succeeded"
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return "cancelled"
	case errors.Is(err, workspace.ErrUnresolved):
		return "unresolved"
	case errors.Is(err, workspace.ErrConflict):
		return "conflict"
	case errors.Is(err, workspace.ErrInvalidCommand):
		return "invalid_command"
	case errors.Is(err, workspace.ErrPathUnsafe):
		return "path_unsafe"
	case errors.Is(err, workspace.ErrTooLarge):
		return "too_large"
	case errors.Is(err, workspace.ErrUnsupported):
		return "unsupported"
	case errors.Is(err, workspace.ErrNotFound):
		return "precondition_failed"
	default:
		return "io"
	}
}

func buildToolSummary(op workspace.Operation, execErr error) string {
	var builder strings.Builder
	builder.WriteString("status=")
	builder.WriteString(string(op.Status))
	if execErr != nil {
		builder.WriteString(" code=")
		builder.WriteString(workspaceFailureCode(execErr))
	}
	for _, stage := range op.Stages {
		fmt.Fprintf(&builder, " stage=%d:%s:%s", stage.Index, stage.Command, stage.Status)
		if stage.Failure != nil {
			builder.WriteByte(':')
			builder.WriteString(stage.Failure.Code)
		}
	}
	return boundText(builder.String(), maxToolSummaryBytes)
}

func boundText(value string, maxBytes int) string {
	if len(value) <= maxBytes {
		return value
	}
	limit := maxBytes
	for limit > 0 && !utf8.RuneStart(value[limit]) {
		limit--
	}
	out := value[:limit]
	if len(out)+3 <= maxBytes {
		return out + "..."
	}
	return out
}

func toolAppendFailure() *failurePlan {
	plan := newFailurePlan(stageTool, outcomeFailed, codeToolFailed, messageToolFailed, StatusFailed)
	return &plan
}

func (s *Service) executeToolCall(ctx context.Context, journalCtx context.Context, caller access.Caller, sessionID, turnID, workspaceID string, call provider.ToolCall) (string, *failurePlan) {
	arguments := boundText(call.Arguments, maxToolArgumentsBytes)
	toolCallID := call.ID
	name := call.Name
	_, err := s.appendSessionEvent(journalCtx, sessionID, toolCallKind, turnID, func(p *eventPayload, _ uint64) {
		p.ToolCallID = &toolCallID
		p.Name = &name
		p.Arguments = &arguments
	})
	if err != nil {
		return "", toolAppendFailure()
	}
	if name != workspaceExecToolName || workspaceID == "" {
		plan := newFailurePlan(stageTool, outcomeFailed, codeInvalidTool, messageInvalidTool, StatusFailed)
		return "", &plan
	}
	source, err := parseToolArguments(call.Arguments)
	if err != nil {
		plan := newFailurePlan(stageTool, outcomeFailed, codeInvalidTool, messageInvalidTool, StatusFailed)
		return "", &plan
	}
	operation, execErr := s.workspaces.Execute(ctx, caller, workspaceID, source)
	summary := buildToolSummary(operation, execErr)
	_, err = s.appendSessionEvent(journalCtx, sessionID, toolResultKind, turnID, func(p *eventPayload, _ uint64) {
		p.ToolCallID = &toolCallID
		p.Content = &summary
	})
	if err != nil {
		return "", toolAppendFailure()
	}
	if id.IsValid(operation.ID, operationIDPrefix) {
		operationID := operation.ID
		_, err = s.appendSessionEvent(journalCtx, sessionID, workspaceOperationKind, turnID, func(p *eventPayload, _ uint64) {
			p.OperationID = &operationID
		})
		if err != nil {
			return "", toolAppendFailure()
		}
	}
	return summary, nil
}
