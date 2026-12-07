package tape

import (
	"context"
	"errors"
	"regexp"
	"strings"
)

var ErrArchived = errors.New("archived")
var ErrStale = errors.New("stale seq")
var ErrLeaseMismatch = errors.New("lease mismatch")
var ErrNoSender = errors.New("no registered sender")
var ErrDuplicateIdempotencyKey = errors.New("duplicate idempotency key")
var ErrGrepPatternTooLarge = errors.New("grep pattern too large")
var ErrInvalidGrepPattern = errors.New("invalid grep pattern")

const MaxGrepPatternBytes = 256

type BlockType string

const (
	BlockText             BlockType = "text"
	BlockToolCall         BlockType = "tool_call"
	BlockToolResult       BlockType = "tool_result"
	BlockReasoningSummary BlockType = "reasoning_summary_text"
)

type CanonicalBlock struct {
	Type                 BlockType
	Text                 string
	CallID               string
	Name                 string
	ArgumentsJSON        string
	IsError              bool
	ContentText          string
	ReasoningSummaryText string
}

type ProviderOpaqueBlock struct {
	Type             string
	OriginProvider   string
	Raw              string
	Signature        string
	EncryptedContent string
	ItemID           string
	ThoughtSignature string
}

type SnapRefs struct {
	InputSnapID  string
	OutputSnapID string
}

type Role string

const (
	RoleUser          Role = "user"
	RoleAssistant     Role = "assistant"
	RoleTool          Role = "tool"
	RoleSystemSummary Role = "system_summary"
)

type ModelSpec struct {
	Provider       string
	EndpointID     string
	ModelID        string
	ThinkingEffort string
}

type ToolDef struct {
	Name         string
	Title        string
	Description  string
	InputSchema  string
	OutputSchema string
	Annotations  string
}

type Preset struct {
	PresetID            string
	SystemPrompt        string
	ToolDefs            []ToolDef
	EditLoweringAdapter string
}

type HLC struct {
	WallMs  int64
	Counter int64
}

func (h *HLC) Next(wallMs int64) HLC {
	if wallMs < h.WallMs {
		wallMs = h.WallMs
	}
	if wallMs == h.WallMs {
		h.Counter++
	} else {
		h.WallMs = wallMs
		h.Counter = 0
	}
	return *h
}

type TapeRecord struct {
	TapeID               string
	Seq                  int
	WriterPrincipal      string
	Role                 Role
	ModelSpec            *ModelSpec
	OriginProvider       string
	HLC                  HLC
	SnapRefs             SnapRefs
	CanonicalBlocks      []CanonicalBlock
	ProviderOpaqueBlocks []ProviderOpaqueBlock
	CallID               string
	IdempotencyKey       string
}

type Tape struct {
	ID             string
	PresetID       string
	ParentTapeID   string
	Archived       bool
	TaintedPrivate bool
	ActiveLease    string
	CurrentSeq     int
	Records        []TapeRecord
}

type Match struct {
	Seq   int
	Role  Role
	Text  string
	Start int
	End   int
}

type Store struct {
	Tapes           map[string]*Tape
	Presets         map[string]Preset
	Senders         map[string]Sender
	IdempotencyKeys map[string]string
	HLC             HLC
	NextID          int
	WallMs          int64
}

func NewStore() *Store {
	return &Store{
		Tapes:           map[string]*Tape{},
		Presets:         map[string]Preset{},
		Senders:         map[string]Sender{},
		IdempotencyKeys: map[string]string{},
	}
}

func (s *Store) RegisterPreset(p Preset) {
	s.Presets[p.PresetID] = p
}

func (s *Store) RegisterSender(name string, sender Sender) {
	if s.Senders == nil {
		s.Senders = map[string]Sender{}
	}
	s.Senders[name] = sender
}

func (s *Store) RegisterPresetForSend(p Preset) {
	s.RegisterPreset(p)
}

func (s *Store) tape(id string) (*Tape, error) {
	t, ok := s.Tapes[id]
	if !ok {
		return nil, ErrStale
	}
	return t, nil
}

func (s *Store) Create(presetID string, parentTapeID string, inheritedTaint bool) (string, error) {
	s.NextID++
	id := "tape-" + itoa(s.NextID)
	if _, ok := s.Presets[presetID]; !ok {
		return "", ErrNoSender
	}
	parentTaint := inheritedTaint
	if parentTapeID != "" {
		if parent, ok := s.Tapes[parentTapeID]; ok {
			parentTaint = parentTaint || parent.TaintedPrivate
		}
	}
	s.Tapes[id] = &Tape{
		ID:             id,
		PresetID:       presetID,
		ParentTapeID:   parentTapeID,
		TaintedPrivate: parentTaint,
		CurrentSeq:     0,
	}
	return id, nil
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

func (s *Store) TaintPrivate(tapeID string) error {
	t, err := s.tape(tapeID)
	if err != nil {
		return err
	}
	t.TaintedPrivate = true
	return nil
}

func (s *Store) AcquireLease(tapeID string, principal string) error {
	t, err := s.tape(tapeID)
	if err != nil {
		return err
	}
	if t.Archived {
		return ErrArchived
	}
	if t.ActiveLease != "" && t.ActiveLease != principal {
		return ErrLeaseMismatch
	}
	t.ActiveLease = principal
	return nil
}

func (s *Store) ReleaseLease(tapeID string, principal string) error {
	t, err := s.tape(tapeID)
	if err != nil {
		return err
	}
	if t.ActiveLease != principal {
		return ErrLeaseMismatch
	}
	t.ActiveLease = ""
	return nil
}

func (s *Store) Append(tapeID string, expectedSeq int, canonical []CanonicalBlock, opaque []ProviderOpaqueBlock, snapRefs SnapRefs, writer string) (int, error) {
	t, err := s.tape(tapeID)
	if err != nil {
		return 0, err
	}
	if t.Archived {
		return 0, ErrArchived
	}
	if t.ActiveLease != "" && t.ActiveLease != writer {
		return 0, ErrLeaseMismatch
	}
	if expectedSeq != t.CurrentSeq {
		return 0, ErrStale
	}
	h := s.HLC.Next(s.WallMs)
	s.WallMs = h.WallMs
	rec := TapeRecord{
		TapeID:               tapeID,
		Seq:                  expectedSeq + 1,
		WriterPrincipal:      writer,
		Role:                 RoleUser,
		HLC:                  h,
		SnapRefs:             snapRefs,
		CanonicalBlocks:      cloneCanonical(canonical),
		ProviderOpaqueBlocks: cloneOpaque(opaque),
	}
	t.Records = append(t.Records, rec)
	t.CurrentSeq = expectedSeq + 1
	return t.CurrentSeq, nil
}

type ProjectedRecord struct {
	TapeRecord
	IncludeProviderOpaque bool
}

type ProjectedRequest struct {
	TapeID      string
	BoundarySeq int
	ModelSpec   ModelSpec
	Preset      Preset
	Records     []ProjectedRecord
}

type SendReceipt struct {
	TapeID         string
	BoundarySeq    int
	AssistantSeq   int
	IdempotencyKey string
}

type Sender interface {
	Send(ctx context.Context, req ProjectedRequest) (Receipt, error)
}

type Receipt struct {
	OriginProvider       string
	CanonicalBlocks      []CanonicalBlock
	ProviderOpaqueBlocks []ProviderOpaqueBlock
	CallID               string
}

func (s *Store) Send(ctx context.Context, tapeID string, expectedSeq int, model ModelSpec, idempotencyKey string, senderName string, writer string) (SendReceipt, error) {
	t, err := s.tape(tapeID)
	if err != nil {
		return SendReceipt{}, err
	}
	if t.Archived {
		return SendReceipt{}, ErrArchived
	}
	if t.ActiveLease != "" && t.ActiveLease != writer {
		return SendReceipt{}, ErrLeaseMismatch
	}
	if expectedSeq != t.CurrentSeq {
		return SendReceipt{}, ErrStale
	}
	if idempotencyKey != "" {
		if _, exists := s.IdempotencyKeys[idempotencyKey]; exists {
			return SendReceipt{}, ErrDuplicateIdempotencyKey
		}
	}
	sender, ok := s.Senders[senderName]
	if !ok || sender == nil {
		return SendReceipt{}, ErrNoSender
	}
	preset := s.Presets[t.PresetID]
	boundary := t.CurrentSeq
	req := ProjectedRequest{TapeID: tapeID, BoundarySeq: boundary, ModelSpec: model, Preset: preset}
	for _, rec := range t.Records {
		if rec.Seq < 1 || rec.Seq > boundary {
			continue
		}
		includeOpaque := rec.OriginProvider == model.Provider && len(rec.ProviderOpaqueBlocks) > 0
		req.Records = append(req.Records, ProjectedRecord{TapeRecord: rec, IncludeProviderOpaque: includeOpaque})
		if !includeOpaque {
			req.Records[len(req.Records)-1].ProviderOpaqueBlocks = nil
		}
	}
	receipt, err := sender.Send(ctx, req)
	if err != nil {
		return SendReceipt{}, err
	}
	h := s.HLC.Next(s.WallMs)
	s.WallMs = h.WallMs
	assistantSeq := t.CurrentSeq + 1
	origin := receipt.OriginProvider
	if origin == "" {
		origin = model.Provider
	}
	rec := TapeRecord{
		TapeID:               tapeID,
		Seq:                  assistantSeq,
		WriterPrincipal:      writer,
		Role:                 RoleAssistant,
		ModelSpec:            &model,
		OriginProvider:       origin,
		HLC:                  h,
		CanonicalBlocks:      cloneCanonical(receipt.CanonicalBlocks),
		ProviderOpaqueBlocks: cloneOpaque(receipt.ProviderOpaqueBlocks),
		CallID:               receipt.CallID,
		IdempotencyKey:       idempotencyKey,
	}
	t.Records = append(t.Records, rec)
	t.CurrentSeq = assistantSeq
	if idempotencyKey != "" {
		s.IdempotencyKeys[idempotencyKey] = tapeID
	}
	return SendReceipt{TapeID: tapeID, BoundarySeq: boundary, AssistantSeq: assistantSeq, IdempotencyKey: idempotencyKey}, nil
}

func (s *Store) Archive(tapeID string) error {
	t, err := s.tape(tapeID)
	if err != nil {
		return err
	}
	t.Archived = true
	t.ActiveLease = ""
	return nil
}

func (s *Store) Read(tapeID string, afterSeq int, limit int) ([]TapeRecord, error) {
	t, err := s.tape(tapeID)
	if err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = 200
	}
	var out []TapeRecord
	for _, rec := range t.Records {
		if rec.Seq <= afterSeq {
			continue
		}
		out = append(out, rec)
		if len(out) >= limit {
			break
		}
	}
	return out, nil
}

func (s *Store) Grep(tapeID string, pattern string, limit int) ([]Match, error) {
	t, err := s.tape(tapeID)
	if err != nil {
		return nil, err
	}
	if len(pattern) > MaxGrepPatternBytes {
		return nil, ErrGrepPatternTooLarge
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, ErrInvalidGrepPattern
	}
	if limit <= 0 {
		limit = 200
	}
	var out []Match
	for _, rec := range t.Records {
		text := canonicalText(rec)
		for _, loc := range re.FindAllStringIndex(text, -1) {
			out = append(out, Match{Seq: rec.Seq, Role: rec.Role, Text: text, Start: loc[0], End: loc[1]})
			if len(out) >= limit {
				return out, nil
			}
		}
	}
	return out, nil
}

func canonicalText(rec TapeRecord) string {
	var parts []string
	for _, b := range rec.CanonicalBlocks {
		parts = append(parts, b.Text, b.Name, b.ArgumentsJSON, b.ContentText, b.ReasoningSummaryText, string(b.Type), b.CallID)
	}
	return strings.Join(parts, "\n")
}

func cloneCanonical(in []CanonicalBlock) []CanonicalBlock {
	out := make([]CanonicalBlock, len(in))
	copy(out, in)
	return out
}

func cloneOpaque(in []ProviderOpaqueBlock) []ProviderOpaqueBlock {
	out := make([]ProviderOpaqueBlock, len(in))
	copy(out, in)
	return out
}
