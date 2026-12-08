package gateway

import (
	"context"
	"encoding/json"
)

type Backend interface {
	WorkspaceAPI
	HistoryAPI
	BranchAPI
	SessionAPI
	ContextAPI
	ApprovalAPI
	FSAPI
	MetaAPI
	ExtensionAPI
	PresetAPI
}

type PresetAPI interface {
	Preset(ctx context.Context, p PresetParams) (PresetResult, error)
}

type ExtensionAPI interface {
	BranchHead(ctx context.Context, p BranchHeadParams) (BranchHeadResult, error)
	SnapshotGet(ctx context.Context, p SnapshotGetParams) (SnapshotGetResult, error)
	TreeList(ctx context.Context, p TreeListParams) (TreeListResult, error)
	TraceQuery(ctx context.Context, p TraceQueryParams) (TraceQueryResult, error)
	FsGrep(ctx context.Context, p FsGrepParams) (FsGrepResult, error)
}

type WorkspaceAPI interface {
	ListRoots(ctx context.Context, p ListRootsParams) (ListRootsResult, error)
}

type HistoryAPI interface {
	Query(ctx context.Context, p QueryParams) (QueryResult, error)
	Diff(ctx context.Context, p DiffParams) (DiffResult, error)
	Reconstruct(ctx context.Context, p ReconstructParams) (ReconstructResult, error)
	Replay(ctx context.Context, p ReplayParams) (ReplayResult, error)
	Fork(ctx context.Context, p ForkParams) (ForkResult, error)
	RollbackTo(ctx context.Context, p RollbackParams) (RollbackResult, error)
}

type BranchAPI interface {
	ListBranches(ctx context.Context, p ListBranchesParams) (ListBranchesResult, error)
}

type SessionAPI interface {
	CreateSession(ctx context.Context, p SessionCreateParams) (SessionCreateResult, error)
	ListSessions(ctx context.Context, p ListSessionsParams) (ListSessionsResult, error)
	GetSession(ctx context.Context, p GetSessionParams) (SessionResult, error)
	ResumeSession(ctx context.Context, p SessionResumeParams) (SessionResumeResult, error)
	CompactSession(ctx context.Context, p SessionCompactParams) (SessionCompactResult, error)
	GetGrants(ctx context.Context, p GetGrantsParams) (GrantsResult, error)
	AppendSession(ctx context.Context, p SessionAppendParams) (SessionAppendResult, error)
	ReadSession(ctx context.Context, p SessionReadParams) (SessionReadResult, error)
	GrepSession(ctx context.Context, p SessionGrepParams) (SessionGrepResult, error)
	GlobSession(ctx context.Context, p SessionGlobParams) (SessionGlobResult, error)
	ArchiveSession(ctx context.Context, p SessionArchiveParams) (SessionArchiveResult, error)
}

type ContextAPI interface {
	CreateContext(ctx context.Context, p ContextCreateParams) (ContextCreateResult, error)
	Read(ctx context.Context, p ReadParams) (ReadResult, error)
	Grep(ctx context.Context, p GrepParams) (GrepResult, error)
	Append(ctx context.Context, p AppendParams) (AppendResult, error)
	Send(ctx context.Context, p SendParams) (SendResult, error)
	ArchiveContext(ctx context.Context, p ContextArchiveParams) (ContextArchiveResult, error)
}

type ApprovalAPI interface {
	ListTickets(ctx context.Context, p ListTicketsParams) (ListTicketsResult, error)
	Decide(ctx context.Context, p DecideParams) (DecideResult, error)
}

type FSAPI interface {
	Cat(ctx context.Context, p CatParams) (CatResult, error)
	SedRange(ctx context.Context, p SedRangeParams) (SedRangeResult, error)
}

type MetaAPI interface {
	MetaList(ctx context.Context, p MetaListParams) (json.RawMessage, error)
	MetaUpsert(ctx context.Context, p MetaUpsertParams) (json.RawMessage, error)
	MetaAddRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error)
	MetaRemoveRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error)
}
