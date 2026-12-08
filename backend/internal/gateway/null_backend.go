package gateway

import (
	"context"
	"encoding/json"
)

type NullBackend struct{}

var _ Backend = NullBackend{}

func (NullBackend) ListRoots(ctx context.Context, p ListRootsParams) (ListRootsResult, error) {
	return ListRootsResult{}, errorf(ErrUnknownWorkspace, "wp_id", p.WPID)
}

func (NullBackend) Query(ctx context.Context, p QueryParams) (QueryResult, error) {
	return QueryResult{}, errorf(ErrUnknownWorkspace, "wp_id", p.WPID)
}

func (NullBackend) Diff(ctx context.Context, p DiffParams) (DiffResult, error) {
	return DiffResult{}, newError(ErrUnknownSnapshot)
}

func (NullBackend) Reconstruct(ctx context.Context, p ReconstructParams) (ReconstructResult, error) {
	return ReconstructResult{}, errorf(ErrUnknownSnapshot, "snap_id", p.SnapID)
}

func (NullBackend) Replay(ctx context.Context, p ReplayParams) (ReplayResult, error) {
	return ReplayResult{}, errorf(ErrUnknownSnapshot, "mode", p.Mode)
}

func (NullBackend) Fork(ctx context.Context, p ForkParams) (ForkResult, error) {
	return ForkResult{}, errorf(ErrUnknownSnapshot, "snap_id", p.SnapID)
}

func (NullBackend) RollbackTo(ctx context.Context, p RollbackParams) (RollbackResult, error) {
	return RollbackResult{}, errorf(ErrUnknownSnapshot, "ref", p.Object.Ref)
}

func (NullBackend) ListBranches(ctx context.Context, p ListBranchesParams) (ListBranchesResult, error) {
	return ListBranchesResult{}, errorf(ErrUnknownWorkspace, "wp_id", p.WPID)
}

func (NullBackend) Preset(ctx context.Context, p PresetParams) (PresetResult, error) {
	return PresetResult{}, errorf(ErrUnauthorizedScope, "reason", "no granted Preset executor")
}

func (NullBackend) CreateSession(ctx context.Context, p SessionCreateParams) (SessionCreateResult, error) {
	return SessionCreateResult{}, newError(ErrUnknownWorkspace)
}

func (NullBackend) ListSessions(ctx context.Context, p ListSessionsParams) (ListSessionsResult, error) {
	return ListSessionsResult{}, newError(ErrUnknownWorkspace)
}

func (NullBackend) GetSession(ctx context.Context, p GetSessionParams) (SessionResult, error) {
	return SessionResult{}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

func (NullBackend) ResumeSession(ctx context.Context, p SessionResumeParams) (SessionResumeResult, error) {
	return SessionResumeResult{}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

func (NullBackend) CompactSession(ctx context.Context, p SessionCompactParams) (SessionCompactResult, error) {
	return SessionCompactResult{}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

func (NullBackend) GetGrants(ctx context.Context, p GetGrantsParams) (GrantsResult, error) {
	return GrantsResult{}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

func (NullBackend) AppendSession(ctx context.Context, p SessionAppendParams) (SessionAppendResult, error) {
	return SessionAppendResult{}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

func (NullBackend) ReadSession(ctx context.Context, p SessionReadParams) (SessionReadResult, error) {
	return SessionReadResult{Items: []SessionEntry{}}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

func (NullBackend) GrepSession(ctx context.Context, p SessionGrepParams) (SessionGrepResult, error) {
	return SessionGrepResult{Items: []SessionEntry{}}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

func (NullBackend) GlobSession(ctx context.Context, p SessionGlobParams) (SessionGlobResult, error) {
	return SessionGlobResult{Items: []SessionEntry{}}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

func (NullBackend) ArchiveSession(ctx context.Context, p SessionArchiveParams) (SessionArchiveResult, error) {
	return SessionArchiveResult{}, errorf(ErrUnknownSession, "session_id", p.SessionID)
}

func (NullBackend) CreateContext(ctx context.Context, p ContextCreateParams) (ContextCreateResult, error) {
	return ContextCreateResult{}, newError(ErrUnknownWorkspace)
}

func (NullBackend) Read(ctx context.Context, p ReadParams) (ReadResult, error) {
	return ReadResult{}, errorf(ErrArchivedContext, "context_id", p.ContextID)
}

func (NullBackend) Grep(ctx context.Context, p GrepParams) (GrepResult, error) {
	return GrepResult{}, errorf(ErrArchivedContext, "context_id", p.ContextID)
}

func (NullBackend) Append(ctx context.Context, p AppendParams) (AppendResult, error) {
	return AppendResult{}, errorf(ErrArchivedContext, "context_id", p.ContextID)
}

func (NullBackend) Send(ctx context.Context, p SendParams) (SendResult, error) {
	return SendResult{}, errorf(ErrArchivedContext, "context_id", p.ContextID)
}

func (NullBackend) ArchiveContext(ctx context.Context, p ContextArchiveParams) (ContextArchiveResult, error) {
	return ContextArchiveResult{}, errorf(ErrContextNotFound, "context_id", p.ContextID)
}

func (NullBackend) ListTickets(ctx context.Context, p ListTicketsParams) (ListTicketsResult, error) {
	return ListTicketsResult{}, newError(ErrTicketNotFound)
}

func (NullBackend) Decide(ctx context.Context, p DecideParams) (DecideResult, error) {
	return DecideResult{}, errorf(ErrTicketNotFound, "ticket_id", p.TicketID)
}

func (NullBackend) Cat(ctx context.Context, p CatParams) (CatResult, error) {
	return CatResult{}, errorf(ErrStaleBaseSnap, "base_snap_id", p.BaseSnapID)
}

func (NullBackend) SedRange(ctx context.Context, p SedRangeParams) (SedRangeResult, error) {
	return SedRangeResult{}, errorf(ErrStaleBaseSnap, "base_snap_id", p.BaseSnapID)
}

func (NullBackend) MetaList(ctx context.Context, p MetaListParams) (json.RawMessage, error) {
	return nil, errorf(ErrUnknownWorkspace, "entity", p.Entity)
}

func (NullBackend) MetaUpsert(ctx context.Context, p MetaUpsertParams) (json.RawMessage, error) {
	return nil, errorf(ErrUnknownWorkspace, "entity", p.Entity)
}

func (NullBackend) MetaAddRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error) {
	return nil, errorf(ErrUnknownWorkspace, "entity", p.Entity)
}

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
