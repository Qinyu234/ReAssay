package workspace

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"unicode/utf8"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/id"
	"reassay/internal/kernel/journal"
)

const (
	registrationKind   = "workspace.registered"
	workspaceAggregate = "workspace"
	operationAggregate = "workspace_operation"

	maxNameRunes      = 120
	defaultOpListSize = 50
	maxOpListSize     = 200
)

type Service struct {
	st            *journal.Store
	mu            sync.RWMutex
	registerMu    sync.Mutex
	workspaces    map[string]Workspace
	operations    map[string]*Operation
	opByWorkspace map[string][]string
	locks         map[string]*sync.Mutex

	stageHook func(int)

	registrationOrder []string
}

func New(st *journal.Store) (*Service, error) {
	if st == nil {
		return nil, errors.New("workspace: store is required")
	}
	records, err := st.Read(context.Background(), journal.Filter{})
	if err != nil {
		return nil, fmt.Errorf("workspace: read journal: %w", err)
	}
	s := &Service{
		st:                st,
		workspaces:        make(map[string]Workspace),
		operations:        make(map[string]*Operation),
		opByWorkspace:     make(map[string][]string),
		locks:             make(map[string]*sync.Mutex),
		registrationOrder: []string{},
	}
	if err := replayRecords(s, records); err != nil {
		return nil, err
	}
	return s, nil
}

func (s *Service) refresh(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	records, err := s.st.Read(ctx, journal.Filter{})
	if err != nil {
		return fmt.Errorf("workspace: read journal: %w", err)
	}
	fresh := &Service{
		st:                s.st,
		workspaces:        make(map[string]Workspace),
		operations:        make(map[string]*Operation),
		opByWorkspace:     make(map[string][]string),
		locks:             make(map[string]*sync.Mutex),
		registrationOrder: []string{},
	}
	if err := replayRecords(fresh, records); err != nil {
		return err
	}
	s.workspaces = fresh.workspaces
	s.operations = fresh.operations
	s.opByWorkspace = fresh.opByWorkspace
	s.registrationOrder = fresh.registrationOrder

	for workspaceID, lock := range fresh.locks {
		if s.locks[workspaceID] == nil {
			s.locks[workspaceID] = lock
		}
	}
	return nil
}

func (s *Service) Register(ctx context.Context, caller access.Caller, in Registration) (Workspace, error) {
	if err := ctx.Err(); err != nil {
		return Workspace{}, err
	}
	if !caller.Admin {
		return Workspace{}, fmt.Errorf("%w: registration requires admin", ErrForbidden)
	}

	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > maxNameRunes {
		return Workspace{}, fmt.Errorf("%w: name must contain 1..%d characters", ErrInvalidRoot, maxNameRunes)
	}
	rawRoot := strings.TrimSpace(in.Root)
	if rawRoot == "" {
		return Workspace{}, fmt.Errorf("%w: root is required", ErrInvalidRoot)
	}

	absolute, err := filepath.Abs(rawRoot)
	if err != nil {
		return Workspace{}, fmt.Errorf("%w: resolve root: %w", ErrInvalidRoot, sanitizeIOError(err))
	}
	linkInfo, err := os.Lstat(absolute)
	if err != nil {
		return Workspace{}, fmt.Errorf("%w: inspect root: %w", ErrInvalidRoot, sanitizeIOError(err))
	}
	if linkInfo.Mode()&os.ModeSymlink != 0 || hasReparsePoint(linkInfo) {
		return Workspace{}, fmt.Errorf("%w: root must not be a link or junction", ErrInvalidRoot)
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err != nil {
		return Workspace{}, fmt.Errorf("%w: canonicalize root: %w", ErrInvalidRoot, sanitizeIOError(err))
	}
	info, err := os.Stat(canonical)
	if err != nil {
		return Workspace{}, fmt.Errorf("%w: inspect root: %w", ErrInvalidRoot, sanitizeIOError(err))
	}
	if !info.IsDir() || unsafeFileInfo(info) {
		return Workspace{}, fmt.Errorf("%w: root is not a regular directory", ErrInvalidRoot)
	}
	if criticalRoot(canonical) {
		return Workspace{}, fmt.Errorf("%w: root is a reserved path", ErrInvalidRoot)
	}

	workspaceID, err := id.New("ws")
	if err != nil {
		return Workspace{}, fmt.Errorf("workspace: generate workspace ID: %w", err)
	}

	s.registerMu.Lock()
	defer s.registerMu.Unlock()
	if err := ctx.Err(); err != nil {
		return Workspace{}, err
	}

	s.mu.RLock()
	conflict := false
	for _, existing := range s.workspaces {
		if sameRoot(existing.Root, canonical) {
			conflict = true
			break
		}
	}
	s.mu.RUnlock()
	if conflict {
		return Workspace{}, fmt.Errorf("%w: root is already registered", ErrConflict)
	}

	registered := Registration{Name: name, Root: canonical}
	record, err := s.st.Append(ctx, registrationKind, workspaceAggregate, workspaceID, registered)
	if err != nil {
		return Workspace{}, fmt.Errorf("workspace: append registration: %w", err)
	}
	ws := Workspace{
		ID:           workspaceID,
		Name:         name,
		Root:         canonical,
		RegisteredAt: record.Timestamp,
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	if _, folded := s.workspaces[workspaceID]; !folded {
		s.registrationOrder = append(s.registrationOrder, workspaceID)
	}
	s.workspaces[workspaceID] = ws
	if s.locks[workspaceID] == nil {
		s.locks[workspaceID] = &sync.Mutex{}
	}
	if _, ok := s.opByWorkspace[workspaceID]; !ok {
		s.opByWorkspace[workspaceID] = nil
	}
	return ws, nil
}

func (s *Service) List(ctx context.Context, caller access.Caller) ([]Workspace, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := s.refresh(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	visible := make([]Workspace, 0, len(s.registrationOrder))
	for _, workspaceID := range s.registrationOrder {
		ws, ok := s.workspaces[workspaceID]
		if !ok || !caller.CanWorkspace(workspaceID, access.Read) {
			continue
		}
		visible = append(visible, ws)
	}
	return visible, nil
}

func (s *Service) Get(ctx context.Context, caller access.Caller, workspaceID string) (Workspace, error) {
	if err := ctx.Err(); err != nil {
		return Workspace{}, err
	}
	if err := s.refresh(ctx); err != nil {
		return Workspace{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	ws, ok := s.workspaces[workspaceID]
	if !ok {
		return Workspace{}, fmt.Errorf("%w: workspace", ErrNotFound)
	}
	if !caller.CanWorkspace(workspaceID, access.Read) {
		return Workspace{}, fmt.Errorf("%w: read workspace", ErrForbidden)
	}
	return ws, nil
}

func (s *Service) Resolve(ctx context.Context, workspaceID string) (Workspace, error) {
	if err := ctx.Err(); err != nil {
		return Workspace{}, err
	}
	if err := s.refresh(ctx); err != nil {
		return Workspace{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	ws, ok := s.workspaces[workspaceID]
	if !ok {
		return Workspace{}, fmt.Errorf("%w: workspace", ErrNotFound)
	}
	return ws, nil
}

func (s *Service) GetOperation(ctx context.Context, caller access.Caller, operationID string) (Operation, error) {
	if err := ctx.Err(); err != nil {
		return Operation{}, err
	}
	if err := s.refresh(ctx); err != nil {
		return Operation{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()

	op, ok := s.operations[operationID]
	if !ok {
		return Operation{}, fmt.Errorf("%w: operation", ErrNotFound)
	}
	if !caller.CanWorkspace(op.WorkspaceID, access.Read) {
		return Operation{}, fmt.Errorf("%w: read operation", ErrForbidden)
	}
	return cloneOperation(op), nil
}

func (s *Service) ListOperations(ctx context.Context, caller access.Caller, workspaceID string, limit int) ([]Operation, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if err := s.refresh(ctx); err != nil {
		return nil, err
	}
	if limit <= 0 {
		limit = defaultOpListSize
	} else if limit > maxOpListSize {
		limit = maxOpListSize
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	if _, ok := s.workspaces[workspaceID]; !ok {
		return nil, fmt.Errorf("%w: workspace", ErrNotFound)
	}
	if !caller.CanWorkspace(workspaceID, access.Read) {
		return nil, fmt.Errorf("%w: list operations", ErrForbidden)
	}

	ids := s.opByWorkspace[workspaceID]
	if len(ids) > limit {
		ids = ids[:limit]
	}
	operations := make([]Operation, 0, len(ids))
	for _, operationID := range ids {
		op, ok := s.operations[operationID]
		if !ok {
			return nil, fmt.Errorf("%w: operation list references missing operation", journal.ErrCorrupt)
		}
		operations = append(operations, cloneOperation(op))
	}
	return operations, nil
}

func criticalRoot(root string) bool {
	normalized := strings.ToLower(strings.ReplaceAll(root, "\\", "/"))
	components := strings.Split(normalized, "/")
	for i, component := range components {
		if component == ".reassay" || component == ".git" || strings.HasPrefix(component, ".env") {
			return true
		}
		if component == "config" || component == "hooks" {
			if i > 0 && components[i-1] == ".git" {
				return true
			}
		}
	}
	return false
}

func sameRoot(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

func cloneOperation(op *Operation) Operation {
	out := *op
	if op.FinishedAt != nil {
		finishedAt := *op.FinishedAt
		out.FinishedAt = &finishedAt
	}
	out.Stages = make([]Stage, len(op.Stages))
	for i := range op.Stages {
		out.Stages[i] = cloneStage(op.Stages[i])
	}
	return out
}

func cloneStage(stage Stage) Stage {
	out := stage
	out.Atoms = make([]Atom, len(stage.Atoms))
	for i := range stage.Atoms {
		out.Atoms[i] = cloneAtom(stage.Atoms[i])
	}
	if stage.Failure != nil {
		failure := *stage.Failure
		out.Failure = &failure
	}
	return out
}

func cloneAtom(atom Atom) Atom {
	out := atom
	if atom.Paths != nil {
		out.Paths = append([]string(nil), atom.Paths...)
	}
	if atom.StartedAt != nil {
		timestamp := *atom.StartedAt
		out.StartedAt = &timestamp
	}
	if atom.PreparedAt != nil {
		timestamp := *atom.PreparedAt
		out.PreparedAt = &timestamp
	}
	if atom.FinishedAt != nil {
		timestamp := *atom.FinishedAt
		out.FinishedAt = &timestamp
	}
	if atom.Inverse != nil {
		inverse := *atom.Inverse
		out.Inverse = &inverse
	}
	if atom.Result != nil {
		out.Result = append(json.RawMessage(nil), atom.Result...)
	}
	if atom.Failure != nil {
		failure := *atom.Failure
		out.Failure = &failure
	}
	return out
}
