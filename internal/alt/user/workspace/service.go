package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/clock"
	"reassay/internal/alt/kernel/filesystem"
	"reassay/internal/alt/kernel/id"
	"reassay/internal/alt/kernel/journal"
)

const (
	workspaceAggregate    = "workspace"
	operationAggregate    = "workspace_operation"
	registrationKind      = "workspace.registered"
	operationStartedKind  = "workspace.operation_started"
	operationFinishedKind = "workspace.operation_finished"
	operationUndoneKind   = "workspace.operation_undone"
	commentKind           = "workspace.file_comment"
	maxNameRunes          = 120
	defaultOperationLimit = 50
	maxOperationLimit     = 200
)

type Service struct {
	store       *journal.Store
	projection  *journal.Projection[workspaceProjection]
	operationMu sync.Mutex
	locksMu     sync.Mutex
	locks       map[string]*sync.Mutex
}

func New(store *journal.Store) (*Service, error) {
	if store == nil {
		return nil, errors.New("workspace: store is required")
	}
	initial := workspaceProjection{Workspaces: make(map[string]Workspace), Operations: make(map[string]Operation), OperationsByWorkspace: make(map[string][]string), Comments: make(map[string][]FileComment)}
	projection, err := journal.NewProjection(store, initial, reduceWorkspace)
	if err != nil {
		return nil, err
	}
	service := &Service{store: store, projection: projection, locks: make(map[string]*sync.Mutex)}
	if err := service.recoverInterrupted(); err != nil {
		return nil, err
	}
	return service, nil
}

func (s *Service) recoverInterrupted() error {
	state, err := s.projection.Snapshot(context.Background())
	if err != nil {
		return err
	}
	for _, operationID := range state.OperationOrder {
		operation := state.Operations[operationID]
		if operation.Status != filesystem.StatusRunning {
			continue
		}
		operation.Status = filesystem.StatusUnresolved
		operation.Decision = access.Decision{Outcome: access.OutcomeHaltedByConflict, ReasonCode: "interrupted"}
		finished := stateClockTimestamp(s.store)
		operation.FinishedAt = &finished
		failure := filesystem.Failure{Code: "interrupted", Message: "the previous process ended before the operation finished"}
		operation.Failure = &failure
		if _, err := s.store.Append(context.Background(), operationFinishedKind, operationAggregate, operationID, operationFinishedPayload{Operation: operation}); err != nil {
			return err
		}
	}
	return nil
}

func (s *Service) Register(ctx context.Context, caller access.Caller, input Registration) (Workspace, error) {
	if err := ctx.Err(); err != nil {
		return Workspace{}, err
	}
	if !caller.Admin {
		return Workspace{}, ErrForbidden
	}
	name := strings.TrimSpace(input.Name)
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes {
		return Workspace{}, ErrInvalidRoot
	}
	rawRoot := strings.TrimSpace(input.Root)
	if rawRoot == "" {
		return Workspace{}, ErrInvalidRoot
	}
	canonical, err := canonicalWorkspaceRoot(rawRoot)
	if err != nil {
		return Workspace{}, ErrInvalidRoot
	}
	workspaceID, err := id.New("ws")
	if err != nil {
		return Workspace{}, err
	}
	state, err := s.projection.Commit(ctx, []journal.Event{{Kind: registrationKind, AggregateType: workspaceAggregate, AggregateID: workspaceID, Payload: Registration{Name: name, Root: canonical}}}, func(state workspaceProjection) workspaceProjection {
		return cloneProjection(state)
	})
	if err != nil {
		return Workspace{}, err
	}
	return state.Workspaces[workspaceID], nil
}

func openRegisteredRoot(registered string) (*os.Root, error) {
	canonical, err := canonicalWorkspaceRoot(registered)
	if err != nil {
		return nil, err
	}
	if filepath.Clean(canonical) != filepath.Clean(registered) {
		return nil, ErrInvalidRoot
	}
	return os.OpenRoot(canonical)
}

func canonicalWorkspaceRoot(raw string) (string, error) {
	absolute, err := filepath.Abs(raw)
	if err != nil {
		return "", ErrInvalidRoot
	}
	if err := rejectLinkedRoot(absolute); err != nil {
		return "", err
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return "", ErrInvalidRoot
	}
	if err := rejectLinkedRoot(canonical); err != nil {
		return "", err
	}
	if criticalWorkspaceRoot(canonical) {
		return "", ErrInvalidRoot
	}
	info, err := os.Stat(canonical)
	if err != nil || !info.IsDir() {
		return "", ErrInvalidRoot
	}
	return canonical, nil
}

func rejectLinkedRoot(absolute string) error {
	volume := filepath.VolumeName(absolute)
	remainder := strings.TrimPrefix(absolute, volume)
	current := volume + string(filepath.Separator)
	for _, component := range strings.FieldsFunc(remainder, func(value rune) bool { return value == filepath.Separator }) {
		current = filepath.Join(current, component)
		info, err := os.Lstat(current)
		if err != nil {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 || hasReparsePoint(current) {
			return ErrInvalidRoot
		}
	}
	return nil
}

func criticalWorkspaceRoot(absolute string) bool {
	volume := filepath.VolumeName(absolute)
	remainder := strings.TrimPrefix(absolute, volume)
	for _, component := range strings.FieldsFunc(remainder, func(value rune) bool { return value == filepath.Separator }) {
		component = strings.ToLower(component)
		if component == ".reassay" || component == ".git" || strings.HasPrefix(component, ".env") {
			return true
		}
	}
	return false
}

func (s *Service) List(ctx context.Context, caller access.Caller) ([]Workspace, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]Workspace, 0, len(state.Order))
	for _, workspaceID := range state.Order {
		workspace := state.Workspaces[workspaceID]
		if caller.Admin || caller.CanWorkspace(workspaceID, access.Read) {
			items = append(items, workspace)
		}
	}
	return items, nil
}

func (s *Service) Get(ctx context.Context, caller access.Caller, workspaceID string) (Workspace, error) {
	if err := ctx.Err(); err != nil {
		return Workspace{}, err
	}
	if !id.IsValid(workspaceID, "ws") {
		return Workspace{}, ErrNotFound
	}
	if !caller.Admin && !caller.CanWorkspace(workspaceID, access.Read) {
		return Workspace{}, ErrForbidden
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Workspace{}, err
	}
	workspace, exists := state.Workspaces[workspaceID]
	if !exists {
		return Workspace{}, ErrNotFound
	}
	return workspace, nil
}

func (s *Service) Resolve(ctx context.Context, workspaceID string) (Workspace, error) {
	if err := ctx.Err(); err != nil {
		return Workspace{}, err
	}
	if !id.IsValid(workspaceID, "ws") {
		return Workspace{}, ErrNotFound
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Workspace{}, err
	}
	workspace, exists := state.Workspaces[workspaceID]
	if !exists {
		return Workspace{}, ErrNotFound
	}
	return workspace, nil
}

func (s *Service) Execute(ctx context.Context, caller access.Caller, workspaceID, source string) (Operation, error) {
	if err := ctx.Err(); err != nil {
		return Operation{}, err
	}
	workspace, err := s.Resolve(ctx, workspaceID)
	if err != nil {
		return Operation{}, err
	}
	if !caller.Admin && !caller.CanWorkspace(workspaceID, access.Write) {
		return Operation{}, ErrForbidden
	}
	plan, decision, err := filesystem.Compile(nil, source)
	if err != nil {
		return Operation{}, err
	}
	if decision.Outcome != access.OutcomeApplied {
		return Operation{}, ErrInvalidCommand
	}
	plan.WorkspaceID = workspaceID
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	mutationLock := s.lockFor(workspaceID)
	mutationLock.Lock()
	defer mutationLock.Unlock()
	started := Operation{ID: plan.ID, WorkspaceID: workspaceID, Source: source, Sequence: s.store.LastSequence() + 1, Status: filesystem.StatusRunning, StartedAt: stateClockTimestamp(s.store), Decision: decision, VerifyAfter: true}
	for _, stagePlan := range plan.Stages {
		stage := Stage{Index: stagePlan.Index, Raw: stagePlan.Raw, Command: stagePlan.Commands[0].Name, Status: filesystem.StatusPending, Atoms: make([]Atom, len(stagePlan.Atoms))}
		for atomIndex, atomPlan := range stagePlan.Atoms {
			stage.Atoms[atomIndex] = Atom{ID: atomPlan.ID, Kind: atomPlan.Kind, StageIndex: stagePlan.Index, Paths: append([]string(nil), atomPlan.Paths...), Status: filesystem.StatusPending}
		}
		started.Stages = append(started.Stages, stage)
	}
	journalContext := context.WithoutCancel(ctx)
	startedRecord, err := s.store.Append(journalContext, operationStartedKind, operationAggregate, plan.ID, operationStartedPayload{Operation: started})
	if err != nil {
		return Operation{}, err
	}
	sequence := startedRecord.Seq
	started.Sequence = sequence
	root, err := openRegisteredRoot(workspace.Root)
	if err != nil {
		return Operation{}, errors.New("workspace: root is unavailable")
	}
	defer root.Close()
	engine, err := filesystem.OpenEngine(root, s.store.Dir())
	if err != nil {
		return Operation{}, err
	}
	result, executeErr := engine.Execute(ctx, plan)
	operation := Operation{ID: result.ID, WorkspaceID: workspaceID, Source: source, Sequence: sequence, Status: result.Status, StartedAt: result.StartedAt, FinishedAt: result.FinishedAt, Stages: result.Stages, Decision: result.Decision, ReadSet: result.ReadSet, VerifyAfter: result.VerifyAfter, Failure: result.Failure}
	if _, err := s.store.Append(journalContext, operationFinishedKind, operationAggregate, plan.ID, operationFinishedPayload{Operation: operation}); err != nil {
		return Operation{}, err
	}
	return operation, executeErr
}

func (s *Service) GetOperation(ctx context.Context, caller access.Caller, operationID string) (Operation, error) {
	if err := ctx.Err(); err != nil {
		return Operation{}, err
	}
	if !id.IsValid(operationID, "op") {
		return Operation{}, ErrNotFound
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Operation{}, err
	}
	operation, exists := state.Operations[operationID]
	if !exists {
		return Operation{}, ErrNotFound
	}
	if !caller.Admin && !caller.CanWorkspace(operation.WorkspaceID, access.Read) {
		return Operation{}, ErrForbidden
	}
	return cloneOperation(operation), nil
}

func (s *Service) ListOperations(ctx context.Context, caller access.Caller, workspaceID string, pagination ...int) ([]Operation, error) {
	page, err := s.OperationPage(ctx, caller, workspaceID, pagination...)
	if err != nil {
		return nil, err
	}
	return page.Items, nil
}

func (s *Service) OperationPage(ctx context.Context, caller access.Caller, workspaceID string, pagination ...int) (OperationPage, error) {
	after := uint64(0)
	limit := defaultOperationLimit
	if len(pagination) > 2 {
		return OperationPage{}, ErrInvalidInput
	}
	if len(pagination) == 1 {
		limit = pagination[0]
	} else if len(pagination) > 1 {
		if pagination[0] < 0 {
			return OperationPage{}, ErrInvalidInput
		}
		after = uint64(pagination[0])
		limit = pagination[1]
	}
	return s.OperationPageCursor(ctx, caller, workspaceID, after, limit)
}

func (s *Service) OperationPageCursor(ctx context.Context, caller access.Caller, workspaceID string, after uint64, limit int) (OperationPage, error) {
	if err := ctx.Err(); err != nil {
		return OperationPage{}, err
	}
	if _, err := s.Resolve(ctx, workspaceID); err != nil {
		return OperationPage{}, err
	}
	if !caller.Admin && !caller.CanWorkspace(workspaceID, access.Read) {
		return OperationPage{}, ErrForbidden
	}
	if limit < 1 || limit > maxOperationLimit {
		return OperationPage{}, ErrInvalidInput
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return OperationPage{}, err
	}
	ids := state.OperationsByWorkspace[workspaceID]
	items := make([]Operation, 0, limit)
	nextAfter := uint64(0)
	for index := len(ids) - 1; index >= 0; index-- {
		operation := state.Operations[ids[index]]
		if after > 0 && operation.Sequence >= after {
			continue
		}
		items = append(items, cloneOperation(operation))
		if len(items) == limit {
			if index > 0 {
				nextAfter = operation.Sequence
			}
			break
		}
	}
	if len(items) > 0 && len(items) < limit {
		nextAfter = 0
	}
	return OperationPage{Items: items, NextAfter: nextAfter}, nil
}

func (s *Service) Eligibility(ctx context.Context, caller access.Caller, operationID string) (Eligibility, error) {
	operation, err := s.GetOperation(ctx, caller, operationID)
	if err != nil {
		return Eligibility{}, err
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Eligibility{}, err
	}
	eligibility := Eligibility{LatestSequence: state.LatestOperationSeq, OperationSequence: operation.Sequence, Proof: "global-latest"}
	fileEligibility := filesystem.UndoEligible(filesystem.TxResult{ID: operation.ID, Status: operation.Status, Stages: operation.Stages, UndoOf: operation.UndoOf, UndoneBy: operation.UndoneBy}, nowTime())
	if !fileEligibility.Eligible {
		eligibility.Reason = fileEligibility.Reason
		return eligibility, nil
	}
	if operation.Sequence != state.LatestOperationSeq {
		eligibility.Reason = "a later operation exists"
		return eligibility, nil
	}
	eligibility.Eligible = true
	eligibility.Reason = fileEligibility.Reason
	return eligibility, nil
}

func (s *Service) Undo(ctx context.Context, caller access.Caller, operationID string) (Operation, error) {
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	operation, err := s.GetOperation(ctx, caller, operationID)
	if err != nil {
		return Operation{}, err
	}
	if !caller.Admin && !caller.CanWorkspace(operation.WorkspaceID, access.Write) {
		return Operation{}, ErrForbidden
	}
	mutationLock := s.lockFor(operation.WorkspaceID)
	mutationLock.Lock()
	defer mutationLock.Unlock()
	operation, err = s.GetOperation(ctx, caller, operationID)
	if err != nil {
		return Operation{}, err
	}
	eligibility, err := s.Eligibility(ctx, caller, operationID)
	if err != nil {
		return Operation{}, err
	}
	if !eligibility.Eligible {
		return Operation{}, ErrConflict
	}
	workspace, err := s.Resolve(ctx, operation.WorkspaceID)
	if err != nil {
		return Operation{}, err
	}
	root, err := openRegisteredRoot(workspace.Root)
	if err != nil {
		return Operation{}, errors.New("workspace: root is unavailable")
	}
	defer root.Close()
	engine, err := filesystem.OpenEngine(root, s.store.Dir())
	if err != nil {
		return Operation{}, err
	}
	result, err := engine.Undo(ctx, filesystem.TxResult{ID: operation.ID, Status: operation.Status, Stages: operation.Stages, UndoOf: operation.UndoOf, UndoneBy: operation.UndoneBy})
	if err != nil {
		if result.ID == "" {
			return Operation{}, err
		}
		failed := Operation{ID: result.ID, WorkspaceID: operation.WorkspaceID, Source: "undo " + operationID, Sequence: s.store.LastSequence() + 1, Status: result.Status, StartedAt: result.StartedAt, FinishedAt: result.FinishedAt, Stages: result.Stages, Decision: result.Decision, ReadSet: result.ReadSet, VerifyAfter: true, UndoOf: operationID, Failure: result.Failure}
		events := []journal.Event{{Kind: operationStartedKind, AggregateType: operationAggregate, AggregateID: failed.ID, Payload: operationStartedPayload{Operation: failed}}, {Kind: operationFinishedKind, AggregateType: operationAggregate, AggregateID: failed.ID, Payload: operationFinishedPayload{Operation: failed}}}
		records, appendErr := s.store.AppendBatch(context.WithoutCancel(ctx), events)
		if appendErr != nil {
			return Operation{}, appendErr
		}
		failed.Sequence = records[0].Seq
		return failed, err
	}
	undo := Operation{ID: result.ID, WorkspaceID: operation.WorkspaceID, Source: "undo " + operationID, Sequence: s.store.LastSequence() + 1, Status: result.Status, StartedAt: result.StartedAt, FinishedAt: result.FinishedAt, Stages: result.Stages, Decision: result.Decision, ReadSet: result.ReadSet, VerifyAfter: true, UndoOf: operationID}
	journalContext := context.WithoutCancel(ctx)
	events := []journal.Event{
		{Kind: operationStartedKind, AggregateType: operationAggregate, AggregateID: undo.ID, Payload: operationStartedPayload{Operation: undo}},
		{Kind: operationFinishedKind, AggregateType: operationAggregate, AggregateID: undo.ID, Payload: operationFinishedPayload{Operation: undo}},
		{Kind: operationUndoneKind, AggregateType: operationAggregate, AggregateID: operationID, Payload: operationUndonePayload{UndoOperationID: undo.ID}},
	}
	records, err := s.store.AppendBatch(journalContext, events)
	if err != nil {
		return Operation{}, err
	}
	undo.Sequence = records[0].Seq
	return undo, nil
}

func (s *Service) UndoGroup(ctx context.Context, caller access.Caller, operationIDs []string) (Operation, error) {
	s.operationMu.Lock()
	defer s.operationMu.Unlock()
	if len(operationIDs) == 0 || len(operationIDs) > 1000 {
		return Operation{}, ErrInvalidInput
	}
	operations := make([]Operation, 0, len(operationIDs))
	seen := make(map[string]bool)
	for _, operationID := range operationIDs {
		if seen[operationID] {
			return Operation{}, ErrConflict
		}
		seen[operationID] = true
		operation, err := s.GetOperation(ctx, caller, operationID)
		if err != nil {
			return Operation{}, err
		}
		if !caller.Admin && !caller.CanWorkspace(operation.WorkspaceID, access.Write) {
			return Operation{}, ErrForbidden
		}
		if !filesystem.UndoEligible(filesystem.TxResult{ID: operation.ID, Status: operation.Status, Stages: operation.Stages, UndoOf: operation.UndoOf, UndoneBy: operation.UndoneBy}, time.Now()).Eligible {
			return Operation{}, ErrConflict
		}
		operations = append(operations, operation)
	}
	sort.Slice(operations, func(left, right int) bool {
		if operations[left].WorkspaceID == operations[right].WorkspaceID {
			return operations[left].Sequence < operations[right].Sequence
		}
		return operations[left].WorkspaceID < operations[right].WorkspaceID
	})
	workspaceID := operations[0].WorkspaceID
	mutationLock := s.lockFor(workspaceID)
	mutationLock.Lock()
	defer mutationLock.Unlock()
	latest := uint64(0)
	for _, operation := range operations {
		if operation.WorkspaceID != workspaceID {
			return Operation{}, ErrConflict
		}
		if operation.Sequence > latest {
			latest = operation.Sequence
		}
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return Operation{}, err
	}
	if state.LatestOperationSeq != latest {
		return Operation{}, ErrConflict
	}
	workspace, err := s.Resolve(ctx, workspaceID)
	if err != nil {
		return Operation{}, err
	}
	root, err := openRegisteredRoot(workspace.Root)
	if err != nil {
		return Operation{}, errors.New("workspace: root is unavailable")
	}
	defer root.Close()
	originals := make([]filesystem.TxResult, len(operations))
	for index, operation := range operations {
		originals[index] = filesystem.TxResult{ID: operation.ID, Status: operation.Status, Stages: operation.Stages, UndoOf: operation.UndoOf, UndoneBy: operation.UndoneBy}
	}
	if err := filesystem.PreflightUndoGroup(root, s.store.Dir(), originals); err != nil {
		return Operation{}, err
	}
	engine, err := filesystem.OpenEngine(root, s.store.Dir())
	if err != nil {
		return Operation{}, err
	}
	groupID, err := id.New("op")
	if err != nil {
		return Operation{}, err
	}
	group := Operation{ID: groupID, WorkspaceID: workspaceID, Source: "undo group", Sequence: s.store.LastSequence() + 1, Status: filesystem.StatusRunning, StartedAt: stateClockTimestamp(s.store), Decision: access.Decision{Outcome: access.OutcomeApplied}, VerifyAfter: true, UndoOf: strings.Join(operationIDs, ",")}
	completed := make([]string, 0, len(originals))
	var groupErr error
	for index := len(originals) - 1; index >= 0; index-- {
		result, err := engine.Undo(ctx, originals[index])
		if result.StartedAt.WallMS > 0 && group.StartedAt.After(result.StartedAt) {
			group.StartedAt = result.StartedAt
		}
		group.FinishedAt = result.FinishedAt
		group.ReadSet = append(group.ReadSet, result.ReadSet...)
		for _, stage := range result.Stages {
			stage.Index = len(group.Stages)
			group.Stages = append(group.Stages, stage)
		}
		if err != nil {
			groupErr = err
			group.Status = filesystem.StatusUnresolved
			group.Decision = access.Decision{Outcome: access.OutcomeHaltedByConflict, ReasonCode: "conflict"}
			failure := filesystem.Failure{Code: "conflict", Message: "reverse unwind could not be fully confirmed"}
			group.Failure = &failure
			break
		}
		completed = append(completed, originals[index].ID)
	}
	if groupErr == nil {
		group.Status = filesystem.StatusSucceeded
	}
	if group.FinishedAt == nil {
		finished := stateClockTimestamp(s.store)
		group.FinishedAt = &finished
	}
	events := []journal.Event{
		{Kind: operationStartedKind, AggregateType: operationAggregate, AggregateID: groupID, Payload: operationStartedPayload{Operation: group}},
		{Kind: operationFinishedKind, AggregateType: operationAggregate, AggregateID: groupID, Payload: operationFinishedPayload{Operation: group}},
	}
	for _, operationID := range completed {
		events = append(events, journal.Event{Kind: operationUndoneKind, AggregateType: operationAggregate, AggregateID: operationID, Payload: operationUndonePayload{UndoOperationID: groupID}})
	}
	records, err := s.store.AppendBatch(context.WithoutCancel(ctx), events)
	if err != nil {
		return Operation{}, err
	}
	group.Sequence = records[0].Seq
	if groupErr != nil {
		return group, groupErr
	}
	return group, nil
}

func (s *Service) TreeDigest(ctx context.Context, caller access.Caller, workspaceID string) (string, error) {
	workspace, err := s.Get(ctx, caller, workspaceID)
	if err != nil {
		return "", err
	}
	root, err := openRegisteredRoot(workspace.Root)
	if err != nil {
		return "", errors.New("workspace: root is unavailable")
	}
	defer root.Close()
	return filesystem.TreeDigest(root)
}

func (s *Service) File(ctx context.Context, caller access.Caller, workspaceID, relPath string) (FileView, error) {
	workspace, err := s.Get(ctx, caller, workspaceID)
	if err != nil {
		return FileView{}, err
	}
	cleaned, err := filesystem.ValidatePath(relPath, false)
	if err != nil {
		return FileView{}, err
	}
	root, err := openRegisteredRoot(workspace.Root)
	if err != nil {
		return FileView{}, errors.New("workspace: root is unavailable")
	}
	defer root.Close()
	engine, err := filesystem.OpenEngine(root, s.store.Dir())
	if err != nil {
		return FileView{}, err
	}
	state, err := engine.State(cleaned)
	if err != nil {
		return FileView{}, err
	}
	view := FileView{State: state}
	if !state.Exists || state.Kind != "file" {
		return view, nil
	}
	data, _, err := engine.ReadFile(cleaned)
	if err != nil {
		return FileView{}, err
	}
	view.Text = string(data)
	return view, nil
}

func (s *Service) FileTraceback(ctx context.Context, caller access.Caller, workspaceID, relPath string) ([]AtomTrace, error) {
	if _, err := s.Get(ctx, caller, workspaceID); err != nil {
		return nil, err
	}
	cleaned, err := filesystem.ValidatePath(relPath, false)
	if err != nil {
		return nil, err
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return nil, err
	}
	trace := make([]AtomTrace, 0)
	for _, operationID := range state.OperationsByWorkspace[workspaceID] {
		operation := state.Operations[operationID]
		if !caller.Admin && !caller.CanWorkspace(workspaceID, access.Read) {
			return nil, ErrForbidden
		}
		for _, stage := range operation.Stages {
			for _, atom := range stage.Atoms {
				for _, atomPath := range atom.Paths {
					if atomPath == cleaned {
						trace = append(trace, AtomTrace{OperationID: operationID, Atom: cloneAtom(atom), Sequence: operation.Sequence})
					}
				}
			}
		}
	}
	return trace, nil
}

func (s *Service) AddComment(ctx context.Context, caller access.Caller, workspaceID, relPath string, line int, author, body string) (FileComment, error) {
	workspace, err := s.Get(ctx, caller, workspaceID)
	if err != nil {
		return FileComment{}, err
	}
	if !caller.Admin && !caller.CanWorkspace(workspaceID, access.Write) {
		return FileComment{}, ErrForbidden
	}
	cleaned, err := filesystem.ValidatePath(relPath, false)
	if err != nil {
		return FileComment{}, err
	}
	if line < 1 || line > 100000 || (author != "human" && author != "agent") || strings.TrimSpace(body) == "" || len(body) > 4096 {
		return FileComment{}, errors.New("workspace: invalid comment")
	}
	commentID, err := id.New("comment")
	if err != nil {
		return FileComment{}, err
	}
	comment := FileComment{ID: commentID, RelPath: cleaned, Line: line, Author: author, Body: strings.TrimSpace(body), CreatedAt: stateClockTimestamp(s.store)}
	projectionState, err := s.projection.Commit(ctx, []journal.Event{{Kind: commentKind, AggregateType: workspaceAggregate, AggregateID: workspaceID, Payload: commentPayload{Comment: comment}}}, func(state workspaceProjection) workspaceProjection {
		return cloneProjection(state)
	})
	if err != nil {
		return FileComment{}, err
	}
	_ = workspace
	return projectionState.Comments[workspaceID][len(projectionState.Comments[workspaceID])-1], nil
}

func (s *Service) InspectReader(ctx context.Context, caller access.Caller, workspaceID, relPath string) (ReaderDocument, error) {
	workspace, err := s.Get(ctx, caller, workspaceID)
	if err != nil {
		return ReaderDocument{}, err
	}
	root, err := openRegisteredRoot(workspace.Root)
	if err != nil {
		return ReaderDocument{}, errors.New("workspace: root is unavailable")
	}
	defer root.Close()
	analysis, err := filesystem.AnalyzeFile(ctx, root, relPath)
	if err != nil {
		return ReaderDocument{}, err
	}
	traceback, err := s.FileTraceback(ctx, caller, workspaceID, relPath)
	if err != nil {
		return ReaderDocument{}, err
	}
	state, err := s.projection.Snapshot(ctx)
	if err != nil {
		return ReaderDocument{}, err
	}
	return ReaderDocument{RelPath: analysis.RelPath, Analysis: analysis, Traceback: traceback, Comments: append([]FileComment(nil), state.Comments[workspaceID]...)}, nil
}

func (s *Service) Close() error {
	s.locksMu.Lock()
	defer s.locksMu.Unlock()
	s.locks = nil
	return nil
}

func (s *Service) lockFor(workspaceID string) *sync.Mutex {
	s.locksMu.Lock()
	defer s.locksMu.Unlock()
	if s.locks == nil {
		s.locks = make(map[string]*sync.Mutex)
	}
	lock := s.locks[workspaceID]
	if lock == nil {
		lock = &sync.Mutex{}
		s.locks[workspaceID] = lock
	}
	return lock
}

func reduceWorkspace(state workspaceProjection, record journal.Record) (workspaceProjection, error) {
	next := cloneProjection(state)
	switch record.AggregateType {
	case workspaceAggregate:
		switch record.Kind {
		case registrationKind:
			var payload Registration
			if err := json.Unmarshal(record.Payload, &payload); err != nil || !id.IsValid(record.AggregateID, "ws") || payload.Name == "" || payload.Root == "" {
				return state, errors.New("workspace: invalid registration")
			}
			if _, exists := next.Workspaces[record.AggregateID]; exists {
				return state, errors.New("workspace: duplicate registration")
			}
			next.Workspaces[record.AggregateID] = Workspace{ID: record.AggregateID, Name: payload.Name, Root: payload.Root, RegisteredAt: record.Timestamp}
			next.Order = append(next.Order, record.AggregateID)
		case commentKind:
			var payload commentPayload
			if err := json.Unmarshal(record.Payload, &payload); err != nil || payload.Comment.ID == "" || payload.Comment.RelPath == "" {
				return state, errors.New("workspace: invalid comment")
			}
			next.Comments[record.AggregateID] = append(next.Comments[record.AggregateID], payload.Comment)
		default:
			return state, errors.New("workspace: unknown aggregate event")
		}
	case operationAggregate:
		switch record.Kind {
		case operationStartedKind:
			var payload operationStartedPayload
			if err := json.Unmarshal(record.Payload, &payload); err != nil || payload.Operation.ID != record.AggregateID || payload.Operation.WorkspaceID == "" {
				return state, errors.New("workspace: invalid operation start")
			}
			if _, exists := next.Operations[record.AggregateID]; exists {
				return state, errors.New("workspace: duplicate operation")
			}
			if _, exists := next.Workspaces[payload.Operation.WorkspaceID]; !exists {
				return state, errors.New("workspace: operation references missing workspace")
			}
			operation := cloneOperation(payload.Operation)
			operation.Sequence = record.Seq
			operation.JournalSeq = record.Seq
			next.LatestOperationSeq = record.Seq
			next.Operations[record.AggregateID] = operation
			next.OperationOrder = append(next.OperationOrder, record.AggregateID)
			next.OperationsByWorkspace[operation.WorkspaceID] = append(next.OperationsByWorkspace[operation.WorkspaceID], record.AggregateID)
		case operationFinishedKind:
			var payload operationFinishedPayload
			if err := json.Unmarshal(record.Payload, &payload); err != nil || payload.Operation.ID != record.AggregateID {
				return state, errors.New("workspace: invalid operation finish")
			}
			operation, exists := next.Operations[record.AggregateID]
			if !exists {
				return state, errors.New("workspace: finish without start")
			}
			finished := cloneOperation(payload.Operation)
			finished.UndoneBy = operation.UndoneBy
			finished.JournalSeq = record.Seq
			next.Operations[record.AggregateID] = finished

		case operationUndoneKind:
			var payload operationUndonePayload
			operation, exists := next.Operations[record.AggregateID]
			if err := json.Unmarshal(record.Payload, &payload); err != nil || !exists || payload.UndoOperationID == "" {
				return state, errors.New("workspace: invalid undo evidence")
			}
			operation.UndoneBy = payload.UndoOperationID
			next.Operations[record.AggregateID] = operation
		default:
			return state, errors.New("workspace: unknown operation event")
		}
	default:
		return state, nil
	}
	return next, nil
}

func hasMutation(operation Operation) bool {
	for _, stage := range operation.Stages {
		for _, atom := range stage.Atoms {
			if atom.Inverse != nil && atom.Status == filesystem.StatusSucceeded {
				return true
			}
		}
	}
	return false
}

func cloneProjection(state workspaceProjection) workspaceProjection {
	next := workspaceProjection{Workspaces: make(map[string]Workspace, len(state.Workspaces)), Operations: make(map[string]Operation, len(state.Operations)), Order: append([]string(nil), state.Order...), OperationOrder: append([]string(nil), state.OperationOrder...), OperationsByWorkspace: make(map[string][]string, len(state.OperationsByWorkspace)), LatestOperationSeq: state.LatestOperationSeq, Comments: make(map[string][]FileComment, len(state.Comments))}
	for key, value := range state.Workspaces {
		next.Workspaces[key] = value
	}
	for key, value := range state.Operations {
		next.Operations[key] = cloneOperation(value)
	}
	for key, value := range state.OperationsByWorkspace {
		next.OperationsByWorkspace[key] = append([]string(nil), value...)
	}
	for key, value := range state.Comments {
		next.Comments[key] = append([]FileComment(nil), value...)
	}
	return next
}

func cloneOperation(operation Operation) Operation {
	stages := operation.Stages
	operation.Stages = make([]Stage, len(stages))
	for stageIndex := range stages {
		operation.Stages[stageIndex] = cloneStage(stages[stageIndex])
	}
	operation.ReadSet = append([]PathState(nil), operation.ReadSet...)
	if operation.Failure != nil {
		failure := *operation.Failure
		operation.Failure = &failure
	}
	if operation.Decision.Challenge != nil {
		challenge := *operation.Decision.Challenge
		operation.Decision.Challenge = &challenge
	}
	return operation
}

func cloneStage(stage Stage) Stage {
	atoms := stage.Atoms
	stage.Atoms = make([]Atom, len(atoms))
	for atomIndex := range atoms {
		stage.Atoms[atomIndex] = cloneAtom(atoms[atomIndex])
	}
	if stage.Failure != nil {
		failure := *stage.Failure
		stage.Failure = &failure
	}
	return stage
}

func cloneAtom(atom Atom) Atom {
	atom.Paths = append([]string(nil), atom.Paths...)
	atom.Result = append(json.RawMessage(nil), atom.Result...)
	if atom.Inverse != nil {
		inverse := *atom.Inverse
		if inverse.TargetBefore != nil {
			target := *inverse.TargetBefore
			inverse.TargetBefore = &target
		}
		atom.Inverse = &inverse
	}
	if atom.Failure != nil {
		failure := *atom.Failure
		atom.Failure = &failure
	}
	return atom
}

func stateClockTimestamp(store *journal.Store) clock.Timestamp {
	return store.Clock().Now()
}

func nowTime() time.Time {
	return time.Now()
}
