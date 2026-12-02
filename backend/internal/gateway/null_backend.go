package gateway

import (
	"context"
	"encoding/json"
)

// NullBackend implements Backend without a store: every method refuses with the
// contract's "unknown workspace/snapshot/context" class. It exists so cmd/reassayd
// boots and serves a real wire surface before the stores land, and so the gateway's
// tests can assert routing without a database.
//
// invariant: no NullBackend method ever succeeds. A "successful" null result would
// let the UI render an empty workspace as if it existed.

// nullWorkspaceID is what NullBackend echoes in refusal detail, so a caller can see
// which object it asked about without a second query.
type NullBackend struct{}

// compile-time proof the fake satisfies the port.
var _ Backend = NullBackend{}

// ListRoots refuses: no workspace is registered.
func (NullBackend) ListRoots(ctx context.Context, p ListRootsParams) (ListRootsResult, error) {
	return ListRootsResult{}, errorf(ErrUnknownWorkspace, "wp_id", p.WPID)
}

// Query refuses: no history exists.
func (NullBackend) Query(ctx context.Context, p QueryParams) (QueryResult, error) {
	return QueryResult{}, errorf(ErrUnknownWorkspace, "wp_id", p.WPID)
}

// Diff refuses: no snapshots exist.
func (NullBackend) Diff(ctx context.Context, p DiffParams) (DiffResult, error) {
	return DiffResult{}, newError(ErrUnknownSnapshot)
}

// Reconstruct refuses: no snapshots exist.
func (NullBackend) Reconstruct(ctx context.Context, p ReconstructParams) (ReconstructResult, error) {
	return ReconstructResult{}, errorf(ErrUnknownSnapshot, "snap_id", p.SnapID)
}

// Fork refuses: no snapshots exist.
func (NullBackend) Fork(ctx context.Context, p ForkParams) (ForkResult, error) {
	return ForkResult{}, errorf(ErrUnknownSnapshot, "snap_id", p.SnapID)
}

// RollbackTo refuses: no snapshots exist.
func (NullBackend) RollbackTo(ctx context.Context, p RollbackParams) (RollbackResult, error) {
	return RollbackResult{}, errorf(ErrUnknownSnapshot, "ref", p.Object.Ref)
}

// ListBranches refuses: no workspace is registered.
func (NullBackend) ListBranches(ctx context.Context, p ListBranchesParams) (ListBranchesResult, error) {
	return ListBranchesResult{}, errorf(ErrUnknownWorkspace, "wp_id", p.WPID)
}

// ListSessions refuses: no sessions exist.
func (NullBackend) ListSessions(ctx context.Context, p ListSessionsParams) (ListSessionsResult, error) {
	return ListSessionsResult{}, newError(ErrUnknownWorkspace)
}

// GetSession refuses: no sessions exist.
func (NullBackend) GetSession(ctx context.Context, p GetSessionParams) (SessionResult, error) {
	return SessionResult{}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

// GetGrants refuses: no sessions exist.
func (NullBackend) GetGrants(ctx context.Context, p GetGrantsParams) (GrantsResult, error) {
	return GrantsResult{}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

// Read refuses: no contexts exist.
func (NullBackend) Read(ctx context.Context, p ReadParams) (ReadResult, error) {
	return ReadResult{}, errorf(ErrArchivedContext, "context_id", p.ContextID)
}

// Grep refuses: no contexts exist.
func (NullBackend) Grep(ctx context.Context, p GrepParams) (GrepResult, error) {
	return GrepResult{}, errorf(ErrArchivedContext, "context_id", p.ContextID)
}

// Append refuses: no contexts exist.
func (NullBackend) Append(ctx context.Context, p AppendParams) (AppendResult, error) {
	return AppendResult{}, errorf(ErrArchivedContext, "context_id", p.ContextID)
}

// Send refuses: no contexts exist, so no reservation can be minted.
func (NullBackend) Send(ctx context.Context, p SendParams) (SendResult, error) {
	return SendResult{}, errorf(ErrArchivedContext, "context_id", p.ContextID)
}

// ListTickets refuses: no tickets exist.
func (NullBackend) ListTickets(ctx context.Context, p ListTicketsParams) (ListTicketsResult, error) {
	return ListTicketsResult{}, newError(ErrTicketNotFound)
}

// Decide refuses: no tickets exist.
func (NullBackend) Decide(ctx context.Context, p DecideParams) (DecideResult, error) {
	return DecideResult{}, errorf(ErrTicketNotFound, "ticket_id", p.TicketID)
}

// Cat refuses: no snapshots exist to read from.
func (NullBackend) Cat(ctx context.Context, p CatParams) (CatResult, error) {
	return CatResult{}, errorf(ErrStaleBaseSnap, "base_snap_id", p.BaseSnapID)
}

// SedRange refuses: no snapshots exist to read from.
func (NullBackend) SedRange(ctx context.Context, p SedRangeParams) (SedRangeResult, error) {
	return SedRangeResult{}, errorf(ErrStaleBaseSnap, "base_snap_id", p.BaseSnapID)
}

// MetaList refuses: no meta tables are wired.
func (NullBackend) MetaList(ctx context.Context, p MetaListParams) (json.RawMessage, error) {
	return nil, errorf(ErrUnknownWorkspace, "entity", p.Entity)
}

// MetaUpsert refuses: no meta tables are wired.
func (NullBackend) MetaUpsert(ctx context.Context, p MetaUpsertParams) (json.RawMessage, error) {
	return nil, errorf(ErrUnknownWorkspace, "entity", p.Entity)
}

// MetaAddRoot refuses: no meta tables are wired.
func (NullBackend) MetaAddRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error) {
	return nil, errorf(ErrUnknownWorkspace, "entity", p.Entity)
}

// MetaRemoveRoot refuses: no meta tables are wired.
func (NullBackend) MetaRemoveRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error) {
	return nil, errorf(ErrUnknownWorkspace, "entity", p.Entity)
}

func (NullBackend) BranchHead(ctx context.Context, p BranchHeadParams) (BranchHeadResult, error) {
	return BranchHeadResult{}, errorf(ErrUnknownSnapshot, "branch_id", p.BranchID)
}

func (NullBackend) SnapshotGet(ctx context.Context, p SnapshotGetParams) (SnapshotGetResult, error) {
	return SnapshotGetResult{}, errorf(ErrUnknownSnapshot, "snap_id", p.SnapID)
}

func (NullBackend) TreeList(ctx context.Context, p TreeListParams) (TreeListResult, error) {
	return TreeListResult{}, errorf(ErrUnknownSnapshot, "base_snap_id", p.BaseSnapID)
}

func (NullBackend) TraceQuery(ctx context.Context, p TraceQueryParams) (TraceQueryResult, error) {
	return TraceQueryResult{Items: []SpanRow{}, Events: []SpanEventRow{}}, errorf(ErrUnknownWorkspace, "reason", "no store")
}

func (NullBackend) FsGrep(ctx context.Context, p FsGrepParams) (FsGrepResult, error) {
	return FsGrepResult{}, errorf(ErrStaleBaseSnap, "base_snap_id", p.BaseSnapID)
}
