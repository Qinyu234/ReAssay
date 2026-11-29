package tape

import (
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"unicode/utf8"

	"reassay/internal/kernel/id"
	"reassay/internal/kernel/journal"
)

type eventPayload struct {
	ID          *string `json:"id"`
	Seq         *uint64 `json:"seq"`
	Title       *string `json:"title,omitempty"`
	ProjectID   *string `json:"project_id,omitempty"`
	WorkspaceID *string `json:"workspace_id,omitempty"`
	Content     *string `json:"content,omitempty"`
	TurnID      *string `json:"turn_id,omitempty"`
	KeyHash     *string `json:"key_hash,omitempty"`
	RequestHash *string `json:"request_hash,omitempty"`
	BoundarySeq *uint64 `json:"boundary_seq,omitempty"`
	ConfigID    *string `json:"configuration_id,omitempty"`
	ConfigRev   *int    `json:"configuration_revision,omitempty"`
	Outcome     *string `json:"outcome,omitempty"`
	Stage       *string `json:"stage,omitempty"`
	Code        *string `json:"code,omitempty"`
	Message     *string `json:"message,omitempty"`
	ToolCallID  *string `json:"tool_call_id,omitempty"`
	Name        *string `json:"name,omitempty"`
	Arguments   *string `json:"arguments,omitempty"`
	OperationID *string `json:"operation_id,omitempty"`
	ParentID   *string `json:"parent_id,omitempty"`
	LineageKind *string `json:"lineage_kind,omitempty"`
	LineageSeq *int    `json:"lineage_seq,omitempty"`
	Receipt    *string `json:"receipt,omitempty"`
}

func decodePayload(record journal.Record) (eventPayload, error) {
	var payload eventPayload
	if len(record.Payload) == 0 {
		return payload, corruptRecord(record, "empty payload")
	}
	if err := json.Unmarshal(record.Payload, &payload); err != nil {
		return payload, corruptRecord(record, "invalid payload: %v", err)
	}
	if payload.ID == nil || !id.IsValid(*payload.ID, eventIDPrefix) {
		return payload, corruptRecord(record, "invalid event ID")
	}
	if payload.Seq == nil || *payload.Seq == 0 || *payload.Seq == math.MaxUint64 {
		return payload, corruptRecord(record, "invalid sequence")
	}
	if err := validateKindPayload(record, payload); err != nil {
		return payload, err
	}
	return payload, nil
}

func validateKindPayload(record journal.Record, p eventPayload) error {
	switch record.Kind {
	case turnStartedKind:
		if p.KeyHash == nil || !validHash(*p.KeyHash) {
			return corruptRecord(record, "turn.started requires a valid key hash")
		}
		if p.RequestHash == nil || !validHash(*p.RequestHash) {
			return corruptRecord(record, "turn.started requires a valid request hash")
		}
		if p.BoundarySeq == nil || *p.BoundarySeq != *p.Seq {
			return corruptRecord(record, "boundary sequence does not match the event")
		}
		if p.ConfigID == nil || !id.IsValid(*p.ConfigID, configurationIDPrefix) {
			return corruptRecord(record, "turn.started requires a valid configuration ID")
		}
		if p.ConfigRev == nil || *p.ConfigRev < 1 {
			return corruptRecord(record, "turn.started requires a configuration revision of at least one")
		}
		if p.WorkspaceID != nil && !id.IsValid(*p.WorkspaceID, workspaceIDPrefix) {
			return corruptRecord(record, "turn.started has an invalid workspace ID")
		}
	case turnRespondedKind:
		if p.Outcome == nil || *p.Outcome != outcomeResponded {
			return corruptRecord(record, "turn.responded requires the responded outcome")
		}
	case turnFailedKind:
		if p.Stage == nil || !validStage(*p.Stage) {
			return corruptRecord(record, "turn.failed has an invalid stage")
		}
		if p.Outcome == nil || !validOutcome(*p.Outcome) {
			return corruptRecord(record, "turn.failed has an invalid outcome")
		}
		if p.Code == nil || *p.Code == "" {
			return corruptRecord(record, "turn.failed requires a code")
		}
		if p.Message == nil {
			return corruptRecord(record, "turn.failed requires a message")
		}
	case toolCallKind:
		if p.ToolCallID == nil || *p.ToolCallID == "" {
			return corruptRecord(record, "tool.call requires a tool call ID")
		}
		if p.Name == nil || *p.Name == "" {
			return corruptRecord(record, "tool.call requires a name")
		}
		if p.Arguments == nil {
			return corruptRecord(record, "tool.call requires arguments")
		}
	case toolResultKind:
		if p.ToolCallID == nil || *p.ToolCallID == "" {
			return corruptRecord(record, "tool.result requires a tool call ID")
		}
		if p.Content == nil {
			return corruptRecord(record, "tool.result requires content")
		}
	case workspaceOperationKind:
		if p.OperationID == nil || !id.IsValid(*p.OperationID, operationIDPrefix) {
			return corruptRecord(record, "workspace.operation requires a valid operation ID")
		}
	}
	return nil
}

func validHash(value string) bool {
	if len(value) != hashHexRunes {
		return false
	}
	for index := 0; index < len(value); index++ {
		char := value[index]
		if !(char >= '0' && char <= '9' || char >= 'a' && char <= 'f') {
			return false
		}
	}
	return true
}

func validStage(value string) bool {
	switch value {
	case stageValidation, stageHandoff, stageDelivery, stageProviderResponse, stageProtocol, stageTool, stageCancelled:
		return true
	default:
		return false
	}
}

func validOutcome(value string) bool {
	switch value {
	case outcomeNotSent, outcomeDeliveryUnknown, outcomeReceived, outcomeResponded, outcomeFailed:
		return true
	default:
		return false
	}
}

func validTitle(title string) bool {
	return title != "" && title == strings.TrimSpace(title) && utf8.RuneCountInString(title) <= maxTitleRunes
}

func validContent(content string) bool {
	return content != "" && strings.TrimSpace(content) != "" && len(content) <= maxContentBytes
}

func valueOrInt(value *int) int {
	if value == nil {
		return 0
	}
	return *value
}

func valueOrEmpty(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	out := value
	return &out
}

func corruptRecord(record journal.Record, format string, args ...any) error {
	return fmt.Errorf("%w: session record %d (%s): %s", journal.ErrCorrupt, record.Seq, record.Kind, fmt.Sprintf(format, args...))
}
