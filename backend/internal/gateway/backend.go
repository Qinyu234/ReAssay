package gateway

import (
	"context"
	"encoding/json"
)

// This file defines the consumer-side port the gateway dispatches to. The
// concrete backends (store, eh, fsops, cas) are wired in cmd/reassayd; this
// package only knows these interfaces, so it builds and tests with a fake.
//
// Style note (style.md §2 "interfaces ≤5 methods"): each API here is one concept
// and stays at or under 5 methods. Backend is a composite of those focused ports,
// not a fat interface — a backend implements exactly the groups it serves, and
// NullBackend implements all of them with contract-shaped refusals so the binary
// always boots.
//
// invariant: every method in this file appears in api_contract.md §1 and in the
// manifest. TestBackendInterfaceMatchesManifest proves it mechanically, so a
// contract method cannot exist without a port (or vice versa).

// Backend is the full api_contract.md §1 method set, grouped by concept.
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
}

// ExtensionAPI covers §1.7 UI extensions (branch.head / snapshot.get / tree.list /
// trace.query / fs.grep).
type ExtensionAPI interface {
	BranchHead(ctx context.Context, p BranchHeadParams) (BranchHeadResult, error)
	SnapshotGet(ctx context.Context, p SnapshotGetParams) (SnapshotGetResult, error)
	TreeList(ctx context.Context, p TreeListParams) (TreeListResult, error)
	TraceQuery(ctx context.Context, p TraceQueryParams) (TraceQueryResult, error)
	FsGrep(ctx context.Context, p FsGrepParams) (FsGrepResult, error)
}

// WorkspaceAPI covers `workspace.*` (§1.1).
type WorkspaceAPI interface {
	ListRoots(ctx context.Context, p ListRootsParams) (ListRootsResult, error)
}

// HistoryAPI covers `eh.*` and `branch.*` (§1.2) — the only history surface.
type HistoryAPI interface {
	Query(ctx context.Context, p QueryParams) (QueryResult, error)
	Diff(ctx context.Context, p DiffParams) (DiffResult, error)
	Reconstruct(ctx context.Context, p ReconstructParams) (ReconstructResult, error)
	Fork(ctx context.Context, p ForkParams) (ForkResult, error)
	RollbackTo(ctx context.Context, p RollbackParams) (RollbackResult, error)
}

// BranchAPI is the separate `branch.list` port; it is kept apart from HistoryAPI
// so a history-only backend need not serve branch topology.
type BranchAPI interface {
	ListBranches(ctx context.Context, p ListBranchesParams) (ListBranchesResult, error)
}

// SessionAPI covers `session.*` and `session.grant.*` (§1.3, §1.4).
type SessionAPI interface {
	ListSessions(ctx context.Context, p ListSessionsParams) (ListSessionsResult, error)
	GetSession(ctx context.Context, p GetSessionParams) (SessionResult, error)
	GetGrants(ctx context.Context, p GetGrantsParams) (GrantsResult, error)
}

// ContextAPI covers `context.*` (§1.3).
type ContextAPI interface {
	Read(ctx context.Context, p ReadParams) (ReadResult, error)
	Grep(ctx context.Context, p GrepParams) (GrepResult, error)
	Append(ctx context.Context, p AppendParams) (AppendResult, error)
	Send(ctx context.Context, p SendParams) (SendResult, error)
}

// ApprovalAPI covers `approval.*` (§1.4) — human plane only.
type ApprovalAPI interface {
	ListTickets(ctx context.Context, p ListTicketsParams) (ListTicketsResult, error)
	Decide(ctx context.Context, p DecideParams) (DecideResult, error)
}

// FSAPI covers the UI-facing read subset (§1.5).
type FSAPI interface {
	Cat(ctx context.Context, p CatParams) (CatResult, error)
	SedRange(ctx context.Context, p SedRangeParams) (SedRangeResult, error)
}

// MetaAPI covers the admin CRUD surface (§1.6). Each method takes and returns
// opaque JSON because §1.6 pins the DDL columns, not a wire type.
type MetaAPI interface {
	MetaList(ctx context.Context, p MetaListParams) (json.RawMessage, error)
	MetaUpsert(ctx context.Context, p MetaUpsertParams) (json.RawMessage, error)
	MetaAddRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error)
	MetaRemoveRoot(ctx context.Context, p MetaRootParams) (json.RawMessage, error)
}
