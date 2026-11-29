package workspace

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"reassay/internal/kernel/access"
	"reassay/internal/kernel/clock"
	"reassay/internal/kernel/journal"
)

func (s *Service) Undo(ctx context.Context, caller access.Caller, operationID string) (Operation, error) {
	return s.undoWithLatest(ctx, caller, operationID, true)
}

func (s *Service) UndoForced(ctx context.Context, caller access.Caller, operationID string) (Operation, error) {
	return s.undoWithLatest(ctx, caller, operationID, false)
}

type OperationPage struct {
	Items     []Operation `json:"items"`
	NextAfter uint64      `json:"next_after"`
}

func (s *Service) ListOperationsPage(ctx context.Context, caller access.Caller, workspaceID string, after uint64, limit int) (OperationPage, error) {
	page := OperationPage{Items: make([]Operation, 0)}
	if err := ctx.Err(); err != nil {
		return page, err
	}
	if err := s.refresh(ctx); err != nil {
		return page, err
	}
	if limit <= 0 || limit > maxOpListSize {
		limit = defaultOpListSize
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if _, ok := s.workspaces[workspaceID]; !ok {
		return page, fmt.Errorf("%w: workspace", ErrNotFound)
	}
	if !caller.CanWorkspace(workspaceID, access.Read) {
		return page, fmt.Errorf("%w: list operations", ErrForbidden)
	}
	ids := s.opByWorkspace[workspaceID]
	candidates := make([]Operation, 0, len(ids))
	for _, operationID := range ids {
		op, ok := s.operations[operationID]
		if !ok {
			return page, fmt.Errorf("%w: operation list references missing operation", journal.ErrCorrupt)
		}
		clone := cloneOperation(op)
		if clone.Sequence <= after {
			continue
		}
		candidates = append(candidates, clone)
	}
	sort.Slice(candidates, func(i, j int) bool { return candidates[i].Sequence > candidates[j].Sequence })
	if len(candidates) > limit {
		page.NextAfter = candidates[limit-1].Sequence
		candidates = candidates[:limit]
	}
	page.Items = candidates
	return page, nil
}

type Eligibility struct {
	Eligible bool   `json:"eligible"`
	Reason   string `json:"reason"`
}

func (s *Service) Eligibility(ctx context.Context, caller access.Caller, operationID string) (Eligibility, error) {
	if err := ctx.Err(); err != nil {
		return Eligibility{}, err
	}
	if err := s.refresh(ctx); err != nil {
		return Eligibility{}, err
	}
	s.mu.RLock()
	stored, exists := s.operations[operationID]
	var op Operation
	var latest uint64
	if exists {
		op = cloneOperation(stored)
		for _, otherID := range s.opByWorkspace[op.WorkspaceID] {
			other, ok := s.operations[otherID]
			if ok && other.Sequence > latest {
				latest = other.Sequence
			}
		}
	}
	s.mu.RUnlock()
	if !exists {
		return Eligibility{}, fmt.Errorf("%w: operation", ErrNotFound)
	}
	if !caller.CanWorkspace(op.WorkspaceID, access.Write) {
		return Eligibility{}, fmt.Errorf("%w: write workspace", ErrForbidden)
	}
	verdict := checkUndoable(op)
	if verdict != nil {
		return Eligibility{Eligible: false, Reason: verdict.Error()}, nil
	}
	if op.Sequence != latest {
		return Eligibility{Eligible: false, Reason: "a newer operation exists in this workspace"}, nil
	}
	return Eligibility{Eligible: true, Reason: "the operation can be undone"}, nil
}

func ensureLatestOperation(op Operation, latest uint64) error {
	if latest > op.Sequence {
		return fmt.Errorf("%w: a newer operation exists in this workspace", ErrConflict)
	}
	return nil
}

type HistoricalState struct {
	OperationID string          `json:"operation_id"`
	Sequence    uint64          `json:"sequence"`
	State       PathState       `json:"state"`
	At          clock.Timestamp `json:"at"`
}

type FileView struct {
	State      PathState         `json:"state"`
	Text       string            `json:"text,omitempty"`
	Historical []HistoricalState `json:"historical,omitempty"`
}

func (s *Service) FileView(ctx context.Context, caller access.Caller, workspaceID, relativePath string, includeText bool) (FileView, error) {
	if err := ctx.Err(); err != nil {
		return FileView{}, err
	}
	if err := s.refresh(ctx); err != nil {
		return FileView{}, err
	}
	s.mu.RLock()
	ws, ok := s.workspaces[workspaceID]
	s.mu.RUnlock()
	if !ok {
		return FileView{}, fmt.Errorf("%w: workspace", ErrNotFound)
	}
	if !caller.CanWorkspace(workspaceID, access.Read) {
		return FileView{}, fmt.Errorf("%w: read workspace", ErrForbidden)
	}
	h, err := openHost(ws.Root, s.st.Dir())
	if err != nil {
		return FileView{}, err
	}
	defer func() { _ = h.close() }()
	state, err := h.fingerprint(relativePath)
	if err != nil {
		return FileView{}, err
	}
	view := FileView{State: state, Historical: make([]HistoricalState, 0)}
	if includeText && state.Kind == "file" {
		data, err := h.readFileBytes(relativePath)
		if err != nil {
			return FileView{}, err
		}
		view.Text = string(data)
	}
	records, err := s.st.Read(ctx, journal.Filter{AggregateType: operationAggregate})
	if err != nil {
		return FileView{}, err
	}
	for _, record := range records {
		if record.Kind != atomPreparedKind && record.Kind != atomFinishedKind {
			continue
		}
		var payload atomPreparedRecord
		if err := json.Unmarshal(record.Payload, &payload); err != nil {
			continue
		}
		if payload.Inverse.TargetPath != relativePath && payload.Inverse.SourcePath != relativePath {
			continue
		}
		if payload.Inverse.TargetPath == relativePath && payload.Inverse.After.Exists {
			view.Historical = append(view.Historical, HistoricalState{
				OperationID: record.AggregateID,
				Sequence:    record.Seq,
				State:       payload.Inverse.After,
				At:          record.Timestamp,
			})
		}
	}
	return view, nil
}

type Inspection struct {
	WorkspaceID   string        `json:"workspace_id"`
	Root          string        `json:"root"`
	OperationIDs  []string      `json:"operation_ids"`
	Paths         []string      `json:"paths"`
	LatestSeq     uint64        `json:"latest_seq"`
}

func (s *Service) Inspect(ctx context.Context, caller access.Caller, workspaceID string) (Inspection, error) {
	if err := ctx.Err(); err != nil {
		return Inspection{}, err
	}
	if err := s.refresh(ctx); err != nil {
		return Inspection{}, err
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	ws, ok := s.workspaces[workspaceID]
	if !ok {
		return Inspection{}, fmt.Errorf("%w: workspace", ErrNotFound)
	}
	if !caller.CanWorkspace(workspaceID, access.Read) {
		return Inspection{}, fmt.Errorf("%w: read workspace", ErrForbidden)
	}
	ids := append([]string(nil), s.opByWorkspace[workspaceID]...)
	sort.Strings(ids)
	paths := make([]string, 0)
	seen := make(map[string]struct{})
	for _, operationID := range ids {
		op := s.operations[operationID]
		if op == nil {
			continue
		}
		for _, stage := range op.Stages {
			for _, atom := range stage.Atoms {
				for _, path := range atom.Paths {
					if _, ok := seen[path]; ok {
						continue
					}
					seen[path] = struct{}{}
					paths = append(paths, path)
				}
			}
		}
	}
	sort.Strings(paths)
	return Inspection{
		WorkspaceID:  workspaceID,
		Root:         ws.Root,
		OperationIDs: ids,
		Paths:        paths,
		LatestSeq:    s.st.LastSequence(),
	}, nil
}

func inspectRoot(root string) ([]string, error) {
	canonical, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(canonical)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), ".") {
			continue
		}
		names = append(names, entry.Name())
	}
	return names, nil
}

