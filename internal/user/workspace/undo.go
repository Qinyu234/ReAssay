package workspace

import (
	"context"
	"errors"
	"fmt"
	"sync"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/id"
)

type undoCandidate struct {
	ID      string
	Inverse Inverse
}

func undoCandidates(op Operation) []undoCandidate {
	var candidates []undoCandidate
	for _, stage := range op.Stages {
		for _, atom := range stage.Atoms {
			if atom.Inverse == nil {
				continue
			}
			switch atom.Status {
			case StatusSucceeded, StatusUndoFailed:
				candidates = append(candidates, undoCandidate{ID: atom.ID, Inverse: *atom.Inverse})
			}
		}
	}
	return candidates
}

func checkUndoable(op Operation) error {
	if op.FinishedAt == nil {
		return fmt.Errorf("%w: operation is not finished", ErrConflict)
	}
	if op.UndoOf != "" {
		return fmt.Errorf("%w: an undo operation cannot be undone", ErrConflict)
	}
	if op.UndoneBy != "" {
		return fmt.Errorf("%w: operation is already undone", ErrConflict)
	}
	if len(undoCandidates(op)) == 0 {
		return fmt.Errorf("%w: operation has no committed reversible mutations", ErrConflict)
	}
	return nil
}

func syntheticAfter(inverse Inverse) Inverse {
	return Inverse{
		Kind:       inverse.Kind,
		After:      inverse.After,
		TargetPath: inverse.TargetPath,
		SourcePath: inverse.SourcePath,
	}
}

func (s *Service) undoWithLatest(ctx context.Context, caller access.Caller, operationID string, enforceLatest bool) (Operation, error) {
	if err := ctx.Err(); err != nil {
		return Operation{}, err
	}
	if err := s.refresh(ctx); err != nil {
		return Operation{}, err
	}

	s.mu.RLock()
	stored, exists := s.operations[operationID]
	var original Operation
	var ws Workspace
	var lock *sync.Mutex
	if exists {
		original = cloneOperation(stored)
		ws, _ = s.workspaces[original.WorkspaceID]
		lock = s.locks[original.WorkspaceID]
	}
	s.mu.RUnlock()
	if !exists {
		return Operation{}, fmt.Errorf("%w: operation", ErrNotFound)
	}
	if !caller.CanWorkspace(original.WorkspaceID, access.Write) {
		return Operation{}, fmt.Errorf("%w: write workspace", ErrForbidden)
	}
	if ws.ID == "" {
		return Operation{}, fmt.Errorf("%w: workspace", ErrNotFound)
	}
	if lock == nil {
		return Operation{}, fmt.Errorf("%w: workspace lock is unavailable", ErrUnresolved)
	}
	if err := checkUndoable(original); err != nil {
		return Operation{}, err
	}
	s.mu.RLock()
	latest := uint64(0)
	for _, otherID := range s.opByWorkspace[original.WorkspaceID] {
		if other, ok := s.operations[otherID]; ok && other.Sequence > latest {
			latest = other.Sequence
		}
	}
	s.mu.RUnlock()
	if enforceLatest {
		if err := ensureLatestOperation(original, latest); err != nil {
			return Operation{}, err
		}
	}

	h, err := openHost(ws.Root, s.st.Dir())
	if err != nil {
		return Operation{}, err
	}
	defer func() { _ = h.close() }()

	lock.Lock()
	defer lock.Unlock()

	journalCtx := context.WithoutCancel(ctx)

	if err := s.refresh(journalCtx); err != nil {
		return Operation{}, err
	}
	s.mu.RLock()
	stored, exists = s.operations[operationID]
	var current Operation
	if exists {
		current = cloneOperation(stored)
	}
	s.mu.RUnlock()
	if !exists {
		return Operation{}, fmt.Errorf("%w: operation", ErrNotFound)
	}
	if err := checkUndoable(current); err != nil {
		return Operation{}, err
	}
	candidates := undoCandidates(current)

	expected := make(map[string]PathState)
	order := make([]string, 0, len(candidates))
	addPath := func(path string, state PathState) {
		if path == "" {
			return
		}
		if _, seen := expected[path]; !seen {
			order = append(order, path)
		}
		expected[path] = state
	}
	for _, candidate := range candidates {
		inverse := candidate.Inverse
		addPath(inverse.TargetPath, inverse.After)
		if inverse.SourcePath != "" {
			if inverse.Kind == inverseRenameBack {
				addPath(inverse.SourcePath, PathState{Exists: false, Kind: "absent"})
			} else {
				addPath(inverse.SourcePath, inverse.After)
			}
		}
	}
	for _, path := range order {
		if err := h.verifyAfter(Inverse{Kind: inverseRemove, TargetPath: path, After: expected[path]}); err != nil {
			return Operation{}, fmt.Errorf("%w: %s", ErrConflict, failureMessage(codeConflict))
		}
	}

	undoID, err := id.New("op")
	if err != nil {
		return Operation{}, fmt.Errorf("workspace: generate undo operation ID: %w", err)
	}
	source := "undo " + operationID
	stages := []execStage{{Index: 0, Raw: source, Command: "undo"}}
	if _, err := s.st.Append(journalCtx, operationStartedKind, operationAggregate, undoID,
		operationStartedRecord{
			WorkspaceID: current.WorkspaceID,
			Source:      source,
			UndoOf:      operationID,
			Stages:      stages,
		}); err != nil {
		return Operation{}, fmt.Errorf("workspace: append operation_started: %w", err)
	}

	stageStatuses := []Status{StatusSucceeded}
	finishedStatus := StatusSucceeded
	zeroStage := 0
	var undoErr error
	var firstUndoFailure *Failure

	for j := len(candidates) - 1; j >= 0; j-- {
		candidate := candidates[j]
		undoAtomID, err := id.New("atm")
		if err != nil {
			finishedStatus = StatusUnresolved
			stageStatuses[0] = StatusFailed
			undoErr = errors.Join(undoErr, fmt.Errorf("workspace: generate undo atom ID: %w", err))
			if firstUndoFailure == nil {
				firstUndoFailure = failureFor(err)
			}
			continue
		}
		if _, err := s.st.Append(journalCtx, atomUndoStartedKind, operationAggregate, undoID,
			atomUndoRecord{AtomID: undoAtomID, InverseOf: candidate.ID, StageIndex: &zeroStage}); err != nil {
			return Operation{}, errors.Join(undoErr, fmt.Errorf("workspace: append atom_undo_started: %w", err))
		}

		status := StatusSucceeded
		var failure *Failure
		if err := h.verifyAfter(syntheticAfter(candidate.Inverse)); err != nil {
			status = StatusFailed
			failure = failureFor(err)
			undoErr = errors.Join(undoErr, fmt.Errorf("%w: preflight changed before undo", ErrConflict))
		} else if err := h.applyInverse(operationID, candidate.ID, candidate.Inverse); err != nil {
			status = StatusFailed
			failure = failureFor(err)
			undoErr = errors.Join(undoErr, err)
		}
		if status == StatusFailed {
			finishedStatus = StatusUnresolved
			stageStatuses[0] = StatusFailed
			if firstUndoFailure == nil {
				firstUndoFailure = failure
			}
		}
		if _, err := s.st.Append(journalCtx, atomUndoFinishedKind, operationAggregate, undoID,
			atomUndoRecord{AtomID: undoAtomID, InverseOf: candidate.ID, StageIndex: &zeroStage, Status: status, Failure: failure}); err != nil {
			return Operation{}, errors.Join(undoErr, fmt.Errorf("workspace: append atom_undo_finished: %w", err))
		}
	}

	var stageFailures []*Failure
	if firstUndoFailure != nil {
		stageFailures = []*Failure{firstUndoFailure}
	}
	if _, err := s.st.Append(journalCtx, operationFinishedKind, operationAggregate, undoID,
		operationFinishedRecord{Status: finishedStatus, StageStatuses: stageStatuses, StageFailures: stageFailures}); err != nil {
		return Operation{}, errors.Join(undoErr, fmt.Errorf("workspace: append operation_finished: %w", err))
	}
	if finishedStatus == StatusSucceeded {
		if _, err := s.st.Append(journalCtx, operationUndoneKind, operationAggregate, operationID,
			operationUndoneRecord{UndoOperationID: undoID}); err != nil {
			return Operation{}, errors.Join(undoErr, fmt.Errorf("workspace: append operation_undone: %w", err))
		}
	}

	if err := s.refresh(journalCtx); err != nil {
		return Operation{}, errors.Join(undoErr, err)
	}
	s.mu.RLock()
	stored, exists = s.operations[undoID]
	out := Operation{}
	if exists {
		out = cloneOperation(stored)
	}
	s.mu.RUnlock()
	if !exists {
		return out, sanitizeExecutionError(errors.Join(undoErr, fmt.Errorf("%w: undo operation missing after refresh", ErrUnresolved)))
	}
	return out, sanitizeExecutionError(undoErr)
}
