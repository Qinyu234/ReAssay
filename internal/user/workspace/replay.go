package workspace

import (
	"encoding/json"
	"fmt"
	"sync"
	"unicode/utf8"

	"reassay/internal/kernel/journal"
)

const (
	operationStartedKind  = "workspace.operation_started"
	atomStartedKind       = "workspace.atom_started"
	atomPreparedKind      = "workspace.atom_prepared"
	atomFinishedKind      = "workspace.atom_finished"
	atomUndoStartedKind   = "workspace.atom_undo_started"
	atomUndoFinishedKind  = "workspace.atom_undo_finished"
	operationFinishedKind = "workspace.operation_finished"
	operationUndoneKind   = "workspace.operation_undone"
)

func replayRecords(s *Service, records []journal.Record) error {
	atoms := make(map[string]*atomRef)
	flags := make(map[string]*atomFlags)

	for _, record := range records {
		switch record.AggregateType {
		case workspaceAggregate:
			if err := replayRegistration(s, record); err != nil {
				return err
			}
		case operationAggregate:
			if err := replayTransition(s, record, atoms, flags); err != nil {
				return err
			}
		}
	}
	return nil
}

type registrationPayload struct {
	Name *string `json:"name"`
	Root *string `json:"root"`
}

func replayRegistration(s *Service, record journal.Record) error {
	if record.Kind != registrationKind {
		return corruptRecord(record, "unknown workspace transition %q", record.Kind)
	}
	var payload registrationPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.Name == nil || payload.Root == nil || *payload.Name == "" || *payload.Root == "" {
		return corruptRecord(record, "registration requires name and root")
	}
	if utf8.RuneCountInString(*payload.Name) > maxNameRunes {
		return corruptRecord(record, "registered name exceeds %d characters", maxNameRunes)
	}
	if _, exists := s.workspaces[record.AggregateID]; exists {
		return corruptRecord(record, "duplicate workspace ID")
	}
	for _, existing := range s.workspaces {
		if sameRoot(existing.Root, *payload.Root) {
			return corruptRecord(record, "duplicate workspace root")
		}
	}

	ws := Workspace{
		ID:           record.AggregateID,
		Name:         *payload.Name,
		Root:         *payload.Root,
		RegisteredAt: record.Timestamp,
	}
	s.workspaces[ws.ID] = ws
	s.registrationOrder = append(s.registrationOrder, ws.ID)
	s.locks[ws.ID] = &sync.Mutex{}
	return nil
}

type atomRef struct {
	opID       string
	stageIndex int
	atomIndex  int
	undo       bool
}

type atomFlags struct {
	started      bool
	prepared     bool
	finished     bool
	undoStarted  bool
	undoFinished bool
	inverseOf    string
	ref          atomRef
}

func replayTransition(s *Service, record journal.Record, atoms map[string]*atomRef, flags map[string]*atomFlags) error {
	op, exists := s.operations[record.AggregateID]
	if record.Kind == operationStartedKind {
		if exists {
			return corruptRecord(record, "duplicate operation_started")
		}
		return replayOperationStarted(s, record)
	}
	if !exists {
		return corruptRecord(record, "transition before operation_started")
	}

	switch record.Kind {
	case atomStartedKind:
		return replayAtomStarted(record, op, atoms, flags)
	case atomPreparedKind:
		return replayAtomPrepared(record, op, atoms, flags)
	case atomFinishedKind:
		return replayAtomFinished(record, op, atoms, flags)
	case atomUndoStartedKind:
		return replayAtomUndoStarted(s, record, op, atoms, flags)
	case atomUndoFinishedKind:
		return replayAtomUndoFinished(s, record, flags)
	case operationFinishedKind:
		return replayOperationFinished(record, op, flags)
	case operationUndoneKind:
		return replayOperationUndone(s, record, op)
	default:
		return corruptRecord(record, "unknown operation transition %q", record.Kind)
	}
}

type stagePayload struct {
	Index   *int    `json:"index"`
	Raw     *string `json:"raw"`
	Command *string `json:"command"`
}

type operationStartedPayload struct {
	WorkspaceID *string        `json:"workspace_id"`
	Source      *string        `json:"source"`
	Stages      []stagePayload `json:"stages"`
	UndoOf      *string        `json:"undo_of,omitempty"`
}

func replayOperationStarted(s *Service, record journal.Record) error {
	var payload operationStartedPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.WorkspaceID == nil || *payload.WorkspaceID == "" || payload.Source == nil {
		return corruptRecord(record, "operation_started requires workspace_id and source")
	}
	if _, registered := s.workspaces[*payload.WorkspaceID]; !registered {
		return corruptRecord(record, "operation_started references an unregistered workspace")
	}

	stages := make([]Stage, len(payload.Stages))
	for i, stage := range payload.Stages {
		if stage.Index == nil || *stage.Index != i || stage.Raw == nil || stage.Command == nil {
			return corruptRecord(record, "invalid stage %d", i)
		}
		stages[i] = Stage{
			Index:   *stage.Index,
			Raw:     *stage.Raw,
			Command: *stage.Command,
			Status:  StatusPending,
			Atoms:   []Atom{},
		}
	}

	op := &Operation{
		ID:          record.AggregateID,
		WorkspaceID: *payload.WorkspaceID,
		Source:      *payload.Source,
		Sequence:    record.Seq,
		Status:      StatusRunning,
		StartedAt:   record.Timestamp,
		Stages:      stages,
	}
	if payload.UndoOf != nil {
		op.UndoOf = *payload.UndoOf
	}

	s.operations[op.ID] = op
	s.opByWorkspace[op.WorkspaceID] = append(s.opByWorkspace[op.WorkspaceID], op.ID)
	return nil
}

type atomStartedPayload struct {
	AtomID     *string  `json:"atom_id"`
	StageIndex *int     `json:"stage_index"`
	Kind       *string  `json:"kind"`
	Paths      []string `json:"paths"`
}

func replayAtomStarted(record journal.Record, op *Operation, atoms map[string]*atomRef, flags map[string]*atomFlags) error {
	var payload atomStartedPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.AtomID == nil || *payload.AtomID == "" || payload.Kind == nil || *payload.Kind == "" || payload.StageIndex == nil {
		return corruptRecord(record, "atom_started requires atom_id, stage_index, and kind")
	}
	if _, exists := atoms[*payload.AtomID]; exists {
		return corruptRecord(record, "duplicate atom ID")
	}
	index := *payload.StageIndex
	if index < 0 || index >= len(op.Stages) {
		return corruptRecord(record, "atom stage index out of range")
	}
	if op.FinishedAt != nil {
		return corruptRecord(record, "atom_started after operation_finished")
	}

	started := record.Timestamp
	atom := Atom{
		ID:         *payload.AtomID,
		Kind:       *payload.Kind,
		StageIndex: index,
		Paths:      append([]string(nil), payload.Paths...),
		Status:     StatusRunning,
		StartedAt:  &started,
	}
	ref := atomRef{opID: op.ID, stageIndex: index, atomIndex: len(op.Stages[index].Atoms)}
	op.Stages[index].Atoms = append(op.Stages[index].Atoms, atom)
	atoms[atom.ID] = &ref
	flags[atom.ID] = &atomFlags{started: true, ref: ref}
	return nil
}

type inversePayload struct {
	Kind        *string    `json:"kind"`
	Backup      string     `json:"backup,omitempty"`
	Before      *PathState `json:"before"`
	After       *PathState `json:"after"`
	SourcePath  string     `json:"source_path,omitempty"`
	TargetPath  string     `json:"target_path,omitempty"`
	PreviousLen int64      `json:"previous_len,omitempty"`
}

func (p *inversePayload) inverse() Inverse {
	inverse := Inverse{
		Backup:      p.Backup,
		SourcePath:  p.SourcePath,
		TargetPath:  p.TargetPath,
		PreviousLen: p.PreviousLen,
	}
	if p.Kind != nil {
		inverse.Kind = *p.Kind
	}
	if p.Before != nil {
		inverse.Before = *p.Before
	}
	if p.After != nil {
		inverse.After = *p.After
	}
	return inverse
}

type atomPreparedPayload struct {
	AtomID  *string         `json:"atom_id"`
	Inverse *inversePayload `json:"inverse"`
}

func replayAtomPrepared(record journal.Record, op *Operation, atoms map[string]*atomRef, flags map[string]*atomFlags) error {
	var payload atomPreparedPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.AtomID == nil || payload.Inverse == nil || payload.Inverse.Kind == nil || *payload.Inverse.Kind == "" {
		return corruptRecord(record, "atom_prepared requires atom_id and inverse kind")
	}
	state, ok := flags[*payload.AtomID]
	if !ok || !state.started || state.prepared || state.finished {
		return corruptRecord(record, "atom_prepared is out of order")
	}
	ref, ok := atoms[*payload.AtomID]
	if !ok || ref.opID != op.ID {
		return corruptRecord(record, "atom_prepared names an atom from another operation")
	}

	atom := &op.Stages[ref.stageIndex].Atoms[ref.atomIndex]
	prepared := record.Timestamp
	inverse := payload.Inverse.inverse()
	atom.PreparedAt = &prepared
	atom.Inverse = &inverse
	state.prepared = true
	return nil
}

type atomFinishedPayload struct {
	AtomID  *string         `json:"atom_id"`
	Status  *Status         `json:"status"`
	Result  json.RawMessage `json:"result"`
	Failure *Failure        `json:"failure"`
	After   *PathState      `json:"after"`
}

var readAtomKinds = map[string]struct{}{
	AtomKindListDir:  {},
	AtomKindReadFile: {},
	AtomKindStat:     {},
}

func isReadAtomKind(kind string) bool {
	_, ok := readAtomKinds[kind]
	return ok
}

func replayAtomFinished(record journal.Record, op *Operation, atoms map[string]*atomRef, flags map[string]*atomFlags) error {
	var payload atomFinishedPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.AtomID == nil || payload.Status == nil || !validStatus(*payload.Status) {
		return corruptRecord(record, "atom_finished requires atom_id and a valid status")
	}
	state, ok := flags[*payload.AtomID]
	if !ok || !state.started || state.finished {
		return corruptRecord(record, "atom_finished is out of order")
	}
	ref, ok := atoms[*payload.AtomID]
	if !ok || ref.opID != op.ID || ref.undo {
		return corruptRecord(record, "atom_finished names an invalid atom")
	}

	atom := &op.Stages[ref.stageIndex].Atoms[ref.atomIndex]
	if !state.prepared && !isReadAtomKind(atom.Kind) {
		return corruptRecord(record, "mutation atom_finished without atom_prepared")
	}
	finished := record.Timestamp
	atom.Status = *payload.Status
	atom.FinishedAt = &finished
	if len(payload.Result) > 0 {
		atom.Result = append(json.RawMessage(nil), payload.Result...)
	}
	if payload.Failure != nil {
		failure := *payload.Failure
		atom.Failure = &failure
	}
	if payload.After != nil && atom.Inverse != nil {
		atom.Inverse.After = *payload.After
	}
	state.finished = true
	return nil
}

type atomUndoPayload struct {
	AtomID     *string  `json:"atom_id"`
	InverseOf  *string  `json:"inverse_of,omitempty"`
	StageIndex *int     `json:"stage_index,omitempty"`
	Status     *Status  `json:"status,omitempty"`
	Failure    *Failure `json:"failure,omitempty"`
}

func replayAtomUndoStarted(s *Service, record journal.Record, op *Operation, atoms map[string]*atomRef, flags map[string]*atomFlags) error {
	var payload atomUndoPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.AtomID == nil || *payload.AtomID == "" || payload.InverseOf == nil || *payload.InverseOf == "" {
		return corruptRecord(record, "atom_undo_started requires atom_id and inverse_of")
	}
	original, ok := flags[*payload.InverseOf]
	if !ok || !original.finished {
		return corruptRecord(record, "atom_undo_started requires a committed original atom")
	}
	if op.FinishedAt != nil {
		return corruptRecord(record, "atom_undo_started after operation_finished")
	}

	state, exists := flags[*payload.AtomID]
	if exists {
		if state.undoStarted || state.finished || state.ref.opID != op.ID {
			return corruptRecord(record, "undo atom ID is already in use")
		}
		state.undoStarted = true
		state.inverseOf = *payload.InverseOf
		return nil
	}

	ref := atomRef{opID: op.ID, stageIndex: -1, atomIndex: -1, undo: true}
	if payload.StageIndex != nil {
		index := *payload.StageIndex
		if index < 0 || index >= len(op.Stages) {
			return corruptRecord(record, "undo atom stage index out of range")
		}
		paths := []string(nil)
		if original.ref.stageIndex >= 0 && original.ref.atomIndex >= 0 {
			originalOp := s.operations[original.ref.opID]
			paths = append(paths, originalOp.Stages[original.ref.stageIndex].Atoms[original.ref.atomIndex].Paths...)
		}
		started := record.Timestamp
		ref.stageIndex = index
		ref.atomIndex = len(op.Stages[index].Atoms)
		op.Stages[index].Atoms = append(op.Stages[index].Atoms, Atom{
			ID:         *payload.AtomID,
			Kind:       "undo",
			StageIndex: index,
			Paths:      paths,
			Status:     StatusRunning,
			StartedAt:  &started,
		})
	}
	atoms[*payload.AtomID] = &ref
	flags[*payload.AtomID] = &atomFlags{
		undoStarted: true,
		inverseOf:   *payload.InverseOf,
		ref:         ref,
	}
	return nil
}

func replayAtomUndoFinished(s *Service, record journal.Record, flags map[string]*atomFlags) error {
	var payload atomUndoPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.AtomID == nil || payload.Status == nil || !validStatus(*payload.Status) {
		return corruptRecord(record, "atom_undo_finished requires atom_id and a valid status")
	}
	state, ok := flags[*payload.AtomID]
	if !ok || !state.undoStarted || state.undoFinished {
		return corruptRecord(record, "atom_undo_finished is out of order")
	}
	original, ok := flags[state.inverseOf]
	if !ok || !original.finished || original.ref.stageIndex < 0 || original.ref.atomIndex < 0 {
		return corruptRecord(record, "atom_undo_finished names an invalid original atom")
	}

	originalOp := s.operations[original.ref.opID]
	originalAtom := &originalOp.Stages[original.ref.stageIndex].Atoms[original.ref.atomIndex]
	if *payload.Status == StatusSucceeded {
		originalAtom.Status = StatusRolledBack
	} else {
		originalAtom.Status = StatusUndoFailed
	}

	if state.ref.stageIndex >= 0 && state.ref.atomIndex >= 0 {
		undoAtom := &s.operations[state.ref.opID].Stages[state.ref.stageIndex].Atoms[state.ref.atomIndex]
		finished := record.Timestamp
		undoAtom.Status = *payload.Status
		undoAtom.FinishedAt = &finished
		if payload.Failure != nil {
			failure := *payload.Failure
			undoAtom.Failure = &failure
		}
	}
	state.undoFinished = true
	return nil
}

type operationFinishedPayload struct {
	Status        *Status    `json:"status"`
	StageStatuses []Status   `json:"stage_statuses"`
	StageFailures []*Failure `json:"stage_failures,omitempty"`
}

func replayOperationFinished(record journal.Record, op *Operation, flags map[string]*atomFlags) error {
	var payload operationFinishedPayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.Status == nil || !validStatus(*payload.Status) {
		return corruptRecord(record, "operation_finished requires a valid status")
	}
	if payload.StageStatuses == nil || len(payload.StageStatuses) != len(op.Stages) {
		return corruptRecord(record, "operation_finished has the wrong number of stage statuses")
	}
	for _, status := range payload.StageStatuses {
		if !validStatus(status) {
			return corruptRecord(record, "operation_finished has an invalid stage status")
		}
	}
	if payload.StageFailures != nil && len(payload.StageFailures) != len(op.Stages) {
		return corruptRecord(record, "operation_finished has the wrong number of stage failures")
	}
	if op.FinishedAt != nil {
		return corruptRecord(record, "duplicate operation_finished")
	}
	for _, state := range flags {
		if state.ref.opID == op.ID && !state.ref.undo && state.inverseOf == "" && state.started && !state.finished {
			return corruptRecord(record, "operation_finished before atom_finished")
		}
	}

	finished := record.Timestamp
	op.Status = *payload.Status
	op.FinishedAt = &finished
	for i, status := range payload.StageStatuses {
		op.Stages[i].Status = status
		if payload.StageFailures != nil {
			op.Stages[i].Failure = payload.StageFailures[i]
		}
	}
	return nil
}

type operationUndonePayload struct {
	UndoOperationID *string `json:"undo_operation_id"`
}

func replayOperationUndone(s *Service, record journal.Record, op *Operation) error {
	var payload operationUndonePayload
	if err := decodePayload(record, &payload); err != nil {
		return err
	}
	if payload.UndoOperationID == nil || *payload.UndoOperationID == "" {
		return corruptRecord(record, "operation_undone requires undo_operation_id")
	}
	if op.FinishedAt == nil || op.UndoneBy != "" {
		return corruptRecord(record, "operation_undone is out of order")
	}
	undoOp, ok := s.operations[*payload.UndoOperationID]
	if !ok || undoOp.ID == op.ID {
		return corruptRecord(record, "operation_undone names an invalid undo operation")
	}
	if undoOp.FinishedAt == nil {
		return corruptRecord(record, "operation_undone references an unfinished undo operation")
	}
	if undoOp.UndoOf == "" {
		return corruptRecord(record, "operation_undone references an undo operation without undo_of")
	}
	if undoOp.UndoOf != op.ID {
		return corruptRecord(record, "operation_undone has a conflicting undo_of")
	}
	if undoOp.UndoneBy != "" {
		return corruptRecord(record, "operation_undone references an already undone operation")
	}

	op.UndoneBy = undoOp.ID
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

func corruptRecord(record journal.Record, format string, args ...any) error {
	return fmt.Errorf("%w: record %d (%s): %s", journal.ErrCorrupt, record.Seq, record.Kind, fmt.Sprintf(format, args...))
}

func validStatus(status Status) bool {
	switch status {
	case StatusPending, StatusRunning, StatusSucceeded, StatusFailed, StatusSkipped,
		StatusRolledBack, StatusUndoFailed, StatusUnresolved:
		return true
	default:
		return false
	}
}
