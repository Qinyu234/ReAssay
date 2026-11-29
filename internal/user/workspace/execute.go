package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/id"
)

type execStage struct {
	Index   int    `json:"index"`
	Raw     string `json:"raw"`
	Command string `json:"command"`
}

type operationStartedRecord struct {
	WorkspaceID string      `json:"workspace_id"`
	Source      string      `json:"source"`
	UndoOf      string      `json:"undo_of"`
	Stages      []execStage `json:"stages"`
}

type atomStartedRecord struct {
	AtomID     string   `json:"atom_id"`
	StageIndex int      `json:"stage_index"`
	Kind       string   `json:"kind"`
	Paths      []string `json:"paths"`
}

type atomPreparedRecord struct {
	AtomID  string  `json:"atom_id"`
	Inverse Inverse `json:"inverse"`
}

type atomFinishedRecord struct {
	AtomID  string          `json:"atom_id"`
	Status  Status          `json:"status"`
	Result  json.RawMessage `json:"result,omitempty"`
	Failure *Failure        `json:"failure"`
	After   *PathState      `json:"after"`
}

type atomUndoRecord struct {
	AtomID     string   `json:"atom_id"`
	InverseOf  string   `json:"inverse_of"`
	StageIndex *int     `json:"stage_index,omitempty"`
	Status     Status   `json:"status,omitempty"`
	Failure    *Failure `json:"failure,omitempty"`
}

type operationFinishedRecord struct {
	Status        Status     `json:"status"`
	StageStatuses []Status   `json:"stage_statuses"`
	StageFailures []*Failure `json:"stage_failures,omitempty"`
}

type operationUndoneRecord struct {
	UndoOperationID string `json:"undo_operation_id"`
}

const (
	codeInvalidCommand = "invalid_command"
	codePathUnsafe     = "path_unsafe"
	codeTooLarge       = "too_large"
	codeUnsupported    = "unsupported"
	codePrecondition   = "precondition_failed"
	codeIO             = "io"
	codeCancelled      = "cancelled"
	codeConflict       = "conflict"
	codeUnresolved     = "unresolved"
)

func failureCode(err error) string {
	switch {
	case err == nil:
		return codeIO
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		return codeCancelled
	case errors.Is(err, ErrUnresolved):
		return codeUnresolved
	case errors.Is(err, ErrConflict):
		return codeConflict
	case errors.Is(err, ErrInvalidCommand):
		return codeInvalidCommand
	case errors.Is(err, ErrPathUnsafe):
		return codePathUnsafe
	case errors.Is(err, ErrTooLarge):
		return codeTooLarge
	case errors.Is(err, ErrUnsupported):
		return codeUnsupported
	case errors.Is(err, ErrNotFound):
		return codePrecondition
	default:
		return codeIO
	}
}

func failureMessage(code string) string {
	switch code {
	case codeInvalidCommand:
		return "the command is not valid"
	case codePathUnsafe:
		return "the path is not safe for this workspace"
	case codeTooLarge:
		return "the input exceeds the size limit"
	case codeUnsupported:
		return "the operation is not supported"
	case codePrecondition:
		return "a required path state was not present"
	case codeCancelled:
		return "the operation was cancelled"
	case codeConflict:
		return "the path state changed unexpectedly"
	case codeUnresolved:
		return "the outcome could not be confirmed"
	default:
		return "a filesystem operation failed"
	}
}

func failureFor(err error) *Failure {
	code := failureCode(err)
	return &Failure{Code: code, Message: failureMessage(code)}
}

func sanitizeExecutionError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		return fmt.Errorf("%w: %s", context.Canceled, failureMessage(codeCancelled))
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("%w: %s", context.DeadlineExceeded, failureMessage(codeCancelled))
	}
	var sentinel error
	switch failureCode(err) {
	case codeInvalidCommand:
		sentinel = ErrInvalidCommand
	case codePathUnsafe:
		sentinel = ErrPathUnsafe
	case codeTooLarge:
		sentinel = ErrTooLarge
	case codeUnsupported:
		sentinel = ErrUnsupported
	case codePrecondition:
		sentinel = ErrNotFound
	case codeConflict:
		sentinel = ErrConflict
	case codeUnresolved:
		sentinel = ErrUnresolved
	default:
		return fmt.Errorf("workspace: %s", failureMessage(codeIO))
	}
	return fmt.Errorf("%w: %s", sentinel, failureMessage(failureCode(err)))
}

func atomKind(name string) string {
	switch name {
	case "ls":
		return AtomKindListDir
	case "cat":
		return AtomKindReadFile
	case "stat":
		return AtomKindStat
	case "mkdir":
		return AtomKindMkdir
	case "write":
		return AtomKindWriteFile
	case "append":
		return AtomKindAppendFile
	case "rm":
		return AtomKindRemoveFile
	case "mv":
		return AtomKindMoveFile
	case "cp":
		return AtomKindCopyFile
	default:
		return ""
	}
}

func commandPaths(cmd Command) []string {
	if cmd.Name == "mv" || cmd.Name == "cp" {
		return []string{cmd.SourcePath, cmd.TargetPath}
	}
	return []string{cmd.Path}
}

func beforePath(cmd Command) string {
	switch cmd.Name {
	case "mv":
		return cmd.SourcePath
	case "cp":
		return cmd.TargetPath
	default:
		return cmd.Path
	}
}

func neutralInverse(cmd Command, before PathState) Inverse {
	path := beforePath(cmd)
	state := before
	if cmd.Name == "mv" {
		state = PathState{Exists: false, Kind: "absent"}
	}
	return Inverse{Kind: inverseRemove, TargetPath: path, Before: state, After: state}
}

type committedAtom struct {
	ID      string
	Inverse Inverse
}

func (s *Service) Execute(ctx context.Context, caller access.Caller, workspaceID, source string) (Operation, error) {
	if err := ctx.Err(); err != nil {
		return Operation{}, err
	}
	if !caller.CanWorkspace(workspaceID, access.Write) {
		return Operation{}, fmt.Errorf("%w: write workspace", ErrForbidden)
	}
	if err := s.refresh(ctx); err != nil {
		return Operation{}, err
	}

	commands, err := Parse(source)
	if err != nil {
		return Operation{}, fmt.Errorf("%w: %w", ErrInvalidCommand, err)
	}

	s.mu.RLock()
	ws, registered := s.workspaces[workspaceID]
	lock := s.locks[workspaceID]
	s.mu.RUnlock()
	if !registered {
		return Operation{}, fmt.Errorf("%w: workspace", ErrNotFound)
	}
	if lock == nil {
		return Operation{}, fmt.Errorf("%w: workspace lock is unavailable", ErrUnresolved)
	}

	h, err := openHost(ws.Root, s.st.Dir())
	if err != nil {
		return Operation{}, err
	}
	defer func() { _ = h.close() }()

	lock.Lock()
	defer lock.Unlock()

	journalCtx := context.WithoutCancel(ctx)

	opID, err := id.New("op")
	if err != nil {
		return Operation{}, fmt.Errorf("workspace: generate operation ID: %w", err)
	}
	stages := make([]execStage, len(commands))
	for i, cmd := range commands {
		stages[i] = execStage{Index: i, Raw: cmd.Raw, Command: cmd.Name}
	}
	if _, err := s.st.Append(journalCtx, operationStartedKind, operationAggregate, opID,
		operationStartedRecord{WorkspaceID: workspaceID, Source: source, UndoOf: "", Stages: stages}); err != nil {
		return Operation{}, fmt.Errorf("workspace: append operation_started: %w", err)
	}

	stageStatuses := make([]Status, len(commands))
	stageFailures := make([]*Failure, len(commands))
	for i := range stageStatuses {
		stageStatuses[i] = StatusSkipped
	}
	var committed []committedAtom
	var execErr error
	failed := false
	var cancelAppendErr error

	checkCancelAfterStage := func(index int, cmd Command) bool {
		cancelErr := ctx.Err()
		if cancelErr == nil {
			return false
		}
		execErr = cancelErr
		failed = true
		stageStatuses[index] = StatusFailed
		stageFailures[index] = failureFor(cancelErr)
		cancelAppendErr = s.appendCancellationAtom(journalCtx, opID, index, cmd, cancelErr)
		return true
	}

stages:
	for i, cmd := range commands {
		if cancelErr := ctx.Err(); cancelErr != nil {
			execErr = cancelErr
			failed = true
			stageStatuses[i] = StatusFailed
			stageFailures[i] = failureFor(cancelErr)
			if err := s.appendCancellationAtom(journalCtx, opID, i, cmd, cancelErr); err != nil {
				return Operation{}, errors.Join(execErr, err)
			}
			break stages
		}

		atomID, err := id.New("atm")
		if err != nil {
			return Operation{}, errors.Join(execErr, fmt.Errorf("workspace: generate atom ID: %w", err))
		}
		kind := atomKind(cmd.Name)
		paths := commandPaths(cmd)
		if _, err := s.st.Append(journalCtx, atomStartedKind, operationAggregate, opID,
			atomStartedRecord{AtomID: atomID, StageIndex: i, Kind: kind, Paths: paths}); err != nil {
			return Operation{}, errors.Join(execErr, fmt.Errorf("workspace: append atom_started: %w", err))
		}

		if isReadAtomKind(kind) {
			result, state, applyErr := applyExtendedWorkspace(h, cmd)
			finished := atomFinishedRecord{AtomID: atomID, Status: StatusSucceeded, Result: result}
			if applyErr != nil {
				finished.Status = StatusFailed
				finished.Failure = failureFor(applyErr)
				execErr = applyErr
				failed = true
			} else if state.Kind != "" {
				after := state
				finished.After = &after
			}
			if _, err := s.st.Append(journalCtx, atomFinishedKind, operationAggregate, opID, finished); err != nil {
				return Operation{}, errors.Join(execErr, fmt.Errorf("workspace: append atom_finished: %w", err))
			}
			if applyErr != nil {
				stageStatuses[i] = StatusFailed
				stageFailures[i] = finished.Failure
				break stages
			}
			stageStatuses[i] = StatusSucceeded

			if s.stageHook != nil {
				s.stageHook(i)
			}
			if checkCancelAfterStage(i, cmd) {
				if cancelAppendErr != nil {
					return Operation{}, errors.Join(execErr, cancelAppendErr)
				}
				break stages
			}
			continue
		}

		before, prepErr := h.fingerprint(beforePath(cmd))
		var inverse Inverse
		if prepErr == nil {
			inverse, prepErr = h.prepareInverse(opID, atomID, cmd, before)
		}
		if prepErr != nil {
			if _, err := s.st.Append(journalCtx, atomPreparedKind, operationAggregate, opID,
				atomPreparedRecord{AtomID: atomID, Inverse: neutralInverse(cmd, before)}); err != nil {
				return Operation{}, errors.Join(prepErr, fmt.Errorf("workspace: append atom_prepared: %w", err))
			}
			if _, err := s.st.Append(journalCtx, atomFinishedKind, operationAggregate, opID,
				atomFinishedRecord{AtomID: atomID, Status: StatusFailed, Failure: failureFor(prepErr)}); err != nil {
				return Operation{}, errors.Join(prepErr, fmt.Errorf("workspace: append atom_finished: %w", err))
			}
			execErr = prepErr
			failed = true
			stageStatuses[i] = StatusFailed
			stageFailures[i] = failureFor(prepErr)
			break stages
		}

		if _, err := s.st.Append(journalCtx, atomPreparedKind, operationAggregate, opID,
			atomPreparedRecord{AtomID: atomID, Inverse: inverse}); err != nil {
			return Operation{}, fmt.Errorf("workspace: append atom_prepared: %w", err)
		}

		result, state, applyErr := applyExtendedWorkspace(h, cmd)
		if applyErr != nil {
			if _, err := s.st.Append(journalCtx, atomFinishedKind, operationAggregate, opID,
				atomFinishedRecord{AtomID: atomID, Status: StatusFailed, Failure: failureFor(applyErr)}); err != nil {
				return Operation{}, errors.Join(applyErr, fmt.Errorf("workspace: append atom_finished: %w", err))
			}
			execErr = applyErr
			failed = true
			stageStatuses[i] = StatusFailed
			stageFailures[i] = failureFor(applyErr)
			break stages
		}

		inverse.After = state
		after := state
		if _, err := s.st.Append(journalCtx, atomFinishedKind, operationAggregate, opID,
			atomFinishedRecord{AtomID: atomID, Status: StatusSucceeded, Result: result, After: &after}); err != nil {
			return Operation{}, fmt.Errorf("workspace: append atom_finished: %w", err)
		}
		committed = append(committed, committedAtom{ID: atomID, Inverse: inverse})
		stageStatuses[i] = StatusSucceeded
		if s.stageHook != nil {
			s.stageHook(i)
		}
		if checkCancelAfterStage(i, cmd) {
			if cancelAppendErr != nil {
				return Operation{}, errors.Join(execErr, cancelAppendErr)
			}
			break stages
		}
	}

	opStatus := StatusSucceeded
	if failed {
		opStatus = StatusFailed
		if len(committed) > 0 {
			rollbackOK := true
			for j := len(committed) - 1; j >= 0; j-- {
				ca := committed[j]
				undoAtomID, err := id.New("atm")
				if err != nil {
					rollbackOK = false
					execErr = errors.Join(execErr, fmt.Errorf("workspace: generate undo atom ID: %w", err))
					break
				}
				if _, err := s.st.Append(journalCtx, atomUndoStartedKind, operationAggregate, opID,
					atomUndoRecord{AtomID: undoAtomID, InverseOf: ca.ID}); err != nil {
					return Operation{}, errors.Join(execErr, fmt.Errorf("workspace: append atom_undo_started: %w", err))
				}
				status := StatusSucceeded
				var undoFailure *Failure
				if err := h.applyInverse(opID, ca.ID, ca.Inverse); err != nil {
					status = StatusFailed
					undoFailure = failureFor(err)
					rollbackOK = false
					execErr = errors.Join(execErr, fmt.Errorf("%w: rollback could not be confirmed", ErrUnresolved))
				}
				if _, err := s.st.Append(journalCtx, atomUndoFinishedKind, operationAggregate, opID,
					atomUndoRecord{AtomID: undoAtomID, InverseOf: ca.ID, Status: status, Failure: undoFailure}); err != nil {
					return Operation{}, errors.Join(execErr, fmt.Errorf("workspace: append atom_undo_finished: %w", err))
				}
			}
			if rollbackOK {
				opStatus = StatusRolledBack
			} else {
				opStatus = StatusUnresolved
			}
		}
	}

	if _, err := s.st.Append(journalCtx, operationFinishedKind, operationAggregate, opID,
		operationFinishedRecord{Status: opStatus, StageStatuses: stageStatuses, StageFailures: stageFailures}); err != nil {
		return Operation{}, errors.Join(execErr, fmt.Errorf("workspace: append operation_finished: %w", err))
	}

	if err := s.refresh(journalCtx); err != nil {
		return Operation{}, errors.Join(execErr, err)
	}
	s.mu.RLock()
	stored, ok := s.operations[opID]
	out := Operation{}
	if ok {
		out = cloneOperation(stored)
	}
	s.mu.RUnlock()
	if !ok {
		return out, sanitizeExecutionError(errors.Join(execErr, fmt.Errorf("%w: operation missing after refresh", ErrUnresolved)))
	}
	return out, sanitizeExecutionError(execErr)
}

func (s *Service) appendCancellationAtom(ctx context.Context, opID string, index int, cmd Command, cause error) error {
	atomID, err := id.New("atm")
	if err != nil {
		return fmt.Errorf("workspace: generate cancellation atom ID: %w", err)
	}
	kind := atomKind(cmd.Name)
	if _, err := s.st.Append(ctx, atomStartedKind, operationAggregate, opID,
		atomStartedRecord{AtomID: atomID, StageIndex: index, Kind: kind, Paths: commandPaths(cmd)}); err != nil {
		return fmt.Errorf("workspace: append atom_started: %w", err)
	}
	if !isReadAtomKind(kind) {
		if _, err := s.st.Append(ctx, atomPreparedKind, operationAggregate, opID,
			atomPreparedRecord{AtomID: atomID, Inverse: neutralInverse(cmd, PathState{Exists: false, Kind: "absent"})}); err != nil {
			return fmt.Errorf("workspace: append atom_prepared: %w", err)
		}
	}
	_, err = s.st.Append(ctx, atomFinishedKind, operationAggregate, opID,
		atomFinishedRecord{AtomID: atomID, Status: StatusFailed, Failure: failureFor(cause)})
	if err != nil {
		return fmt.Errorf("workspace: append atom_finished: %w", err)
	}
	return nil
}
