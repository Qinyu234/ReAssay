package gateway

import "encoding/json"

// This file is the wire DTO set: one struct per contract signature in
// api_contract.md §1, with the contract's own snake_case JSON names. They exist
// so the gateway can validate params (DisallowUnknownFields) before dispatch and
// so backends receive typed input instead of json.RawMessage.
//
// invariant: field names and optionality match the manifest's generated JSON
// Schema. TestDTOsMatchManifestSchemas asserts it in both directions, so a
// contract edit that changes a parameter name fails here too.

// ---------------------------------------------------------------- §1.1 workspace

// ListRootsParams is `workspace.list_roots({ wp_id })`.
type ListRootsParams struct {
	WPID string `json:"wp_id"`
}

// Root is one mount mapping (`meta_workspace_roots` + `workspace_copy_mounts`).
type Root struct {
	MountPath    string `json:"mount_path"`
	HostPath     string `json:"host_path"`
	IsPrivate    int    `json:"is_private"`
	Live         bool   `json:"live"`
	CopyOfSnapID string `json:"copy_of_snap_id,omitempty"`
}

// ListRootsResult is the `workspace.list_roots` response.
type ListRootsResult struct {
	Roots []Root `json:"roots"`
}

// ------------------------------------------------------------------ §1.2 history

// Hlc is the 2-tuple hybrid logical clock timestamp.
type Hlc struct {
	WallMs  int64 `json:"wall_ms"`
	Counter int64 `json:"counter"`
}

// TimeRange is a half-open [from, to) HLC window.
type TimeRange struct {
	FromHlc *Hlc `json:"from_hlc,omitempty"`
	ToHlc   *Hlc `json:"to_hlc,omitempty"`
}

// HistoryFilter narrows `eh.query`.
type HistoryFilter struct {
	IsReversible    *int   `json:"is_reversible,omitempty"`
	WriterPrincipal string `json:"writer_principal,omitempty"`
}

// QueryParams is `eh.query`.
type QueryParams struct {
	WPID      string         `json:"wp_id"`
	BranchID  string         `json:"branch_id,omitempty"`
	TimeRange *TimeRange     `json:"time_range,omitempty"`
	Scope     string         `json:"scope,omitempty"`
	Filter    *HistoryFilter `json:"filter,omitempty"`
	Cursor    *string        `json:"cursor,omitempty"`
	Limit     *int           `json:"limit,omitempty"`
}

// TxLogRow is one tx_log row as the UI sees it.
type TxLogRow struct {
	TxSeq            int64    `json:"tx_seq"`
	BranchID         string   `json:"branch_id"`
	HlcWallMs        int64    `json:"hlc_wall_ms"`
	HlcCounter       int64    `json:"hlc_counter"`
	BaseSnapID       string   `json:"base_snap_id"`
	NewSnapID        string   `json:"new_snap_id"`
	WriterPrincipal  string   `json:"writer_principal"`
	IsReversible     int      `json:"is_reversible"`
	ChangedPathCount int      `json:"changed_path_count"`
	InvocationIDs    []string `json:"invocation_ids"`
}

// QueryResult is the `eh.query` response.
type QueryResult struct {
	Items      []TxLogRow `json:"items"`
	NextCursor string     `json:"next_cursor,omitempty"`
	HasMore    bool       `json:"has_more"`
}

// DiffObject names what a diff is over.
type DiffObject struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
}

// SnapRef is `{ snap_id }` or `{ hlc }`.
type SnapRef struct {
	SnapID string `json:"snap_id,omitempty"`
	Hlc    *Hlc   `json:"hlc,omitempty"`
}

// DiffParams is `eh.diff`.
type DiffParams struct {
	Object DiffObject `json:"object"`
	A      SnapRef    `json:"a"`
	B      SnapRef    `json:"b"`
}

// Hunk is a git-shaped unified hunk.
type Hunk struct {
	OldStart int      `json:"old_start"`
	OldLines int      `json:"old_lines"`
	NewStart int      `json:"new_start"`
	NewLines int      `json:"new_lines"`
	Lines    []string `json:"lines"`
}

// ChangedPath is one entry of a diff result.
type ChangedPath struct {
	Path  string `json:"path"`
	Kind  string `json:"kind"`
	Hunks []Hunk `json:"hunks,omitempty"`
}

// DiffResult is the `eh.diff` response.
type DiffResult struct {
	ChangedPaths []ChangedPath `json:"changed_paths"`
}

// ReconstructParams is `eh.reconstruct`.
type ReconstructParams struct {
	SnapID string `json:"snap_id"`
	Path   string `json:"path,omitempty"`
}

// ReconstructedFile is the file arm of a reconstruction.
type ReconstructedFile struct {
	ContentBase64 string `json:"content_base64"`
	Truncated     bool   `json:"truncated"`
}

// ReconstructResult is the `eh.reconstruct` response.
type ReconstructResult struct {
	SnapID string             `json:"snap_id"`
	Tree   json.RawMessage    `json:"tree,omitempty"`
	File   *ReconstructedFile `json:"file,omitempty"`
}

// ForkParams is `eh.fork` (agent plane: carries principal_token).
type ForkParams struct {
	SnapID          string `json:"snap_id"`
	TargetMountPath string `json:"target_mount_path"`
	PrincipalToken  string `json:"principal_token"`
}

// ForkResult is the `eh.fork` response.
type ForkResult struct {
	BranchID    string `json:"branch_id"`
	CopyMountID string `json:"copy_mount_id"`
	NewSnapID   string `json:"new_snap_id"`
}

// RollbackTarget is `{ tx_seq }` or `{ hlc }`.
type RollbackTarget struct {
	TxSeq *int64 `json:"tx_seq,omitempty"`
	Hlc   *Hlc   `json:"hlc,omitempty"`
}

// RollbackParams is `eh.rollback_to` (agent plane: carries principal_token).
type RollbackParams struct {
	Object         DiffObject     `json:"object"`
	Target         RollbackTarget `json:"target"`
	PrincipalToken string         `json:"principal_token"`
}

// RollbackResult is the `eh.rollback_to` response.
type RollbackResult struct {
	NewSnapID           string     `json:"new_snap_id"`
	CrossedIrreversible []TxLogRow `json:"crossed_irreversible"`
}

// ListBranchesParams is `branch.list({ wp_id })`.
type ListBranchesParams struct {
	WPID string `json:"wp_id"`
}

// Branch is one row of `branch.list`.
type Branch struct {
	BranchID       string `json:"branch_id"`
	ParentBranchID string `json:"parent_branch_id,omitempty"`
	HeadSnapID     string `json:"head_snap_id"`
	ForkSnapID     string `json:"fork_snap_id,omitempty"`
	VersionSeq     int64  `json:"version_seq"`
}

// ListBranchesResult is the `branch.list` response.
type ListBranchesResult struct {
	Branches []Branch `json:"branches"`
}

// ------------------------------------------------------------------ §1.3 session

// ListSessionsParams is `session.list`.
type ListSessionsParams struct {
	WPID      string  `json:"wp_id,omitempty"`
	WaitState string  `json:"wait_state,omitempty"`
	Cursor    *string `json:"cursor,omitempty"`
	Limit     *int    `json:"limit,omitempty"`
}

// SessionRow is one row of `session.list`.
type SessionRow struct {
	SessionID       string          `json:"session_id"`
	WPID            string          `json:"wp_id"`
	BranchID        string          `json:"branch_id"`
	ParentSessionID string          `json:"parent_session_id,omitempty"`
	ActiveContextID string          `json:"active_context_id"`
	WaitState       string          `json:"wait_state"`
	WaitReasonJSON  json.RawMessage `json:"wait_reason_json,omitempty"`
	TaintedPrivate  int             `json:"tainted_private"`
	ModelSpec       json.RawMessage `json:"model_spec"`
}

// ListSessionsResult is the `session.list` response.
type ListSessionsResult struct {
	Items      []SessionRow `json:"items"`
	NextCursor string       `json:"next_cursor,omitempty"`
	HasMore    bool         `json:"has_more"`
}

// GetSessionParams is `session.get`.
type GetSessionParams struct {
	SessionID string `json:"session_id"`
}

// SessionResult is the `session.get` response.
type SessionResult struct {
	SessionID       string          `json:"session_id"`
	WPID            string          `json:"wp_id"`
	BranchID        string          `json:"branch_id"`
	ParentSessionID string          `json:"parent_session_id,omitempty"`
	ActiveContextID string          `json:"active_context_id"`
	WaitState       string          `json:"wait_state"`
	WaitReasonJSON  json.RawMessage `json:"wait_reason_json,omitempty"`
	TaintedPrivate  int             `json:"tainted_private"`
	ModelSpec       json.RawMessage `json:"model_spec"`
}

// ------------------------------------------------------------------ §1.3 context

// ContentBlock is the canonical block IR.
type ContentBlock struct {
	Kind            string          `json:"kind"`
	Text            string          `json:"text,omitempty"`
	CallID          string          `json:"call_id,omitempty"`
	Name            string          `json:"name,omitempty"`
	ArgsJSON        json.RawMessage `json:"args_json,omitempty"`
	OutputRef       string          `json:"output_ref,omitempty"`
	Truncated       *bool           `json:"truncated,omitempty"`
	OpaqueOriginTag string          `json:"opaque_origin_tag,omitempty"`
	ByteLen         *int64          `json:"byte_len,omitempty"`
}

// ContextEvent is one `context_events` row as the UI sees it.
type ContextEvent struct {
	Seq          int64          `json:"seq"`
	Role         string         `json:"role"`
	Blocks       []ContentBlock `json:"blocks"`
	InputSnapID  string         `json:"input_snap_id,omitempty"`
	OutputSnapID string         `json:"output_snap_id,omitempty"`
	TurnID       string         `json:"turn_id"`
}

// ReadParams is `context.read`.
type ReadParams struct {
	ContextID string  `json:"context_id"`
	FromSeq   *int64  `json:"from_seq,omitempty"`
	ToSeq     *int64  `json:"to_seq,omitempty"`
	Cursor    *string `json:"cursor,omitempty"`
	Limit     *int    `json:"limit,omitempty"`
}

// ReadResult is the `context.read` response.
type ReadResult struct {
	Items       []ContextEvent `json:"items"`
	NextCursor  string         `json:"next_cursor,omitempty"`
	HasMore     bool           `json:"has_more"`
	BoundarySeq int64          `json:"boundary_seq"`
}

// GrepParams is `context.grep`.
type GrepParams struct {
	ContextID string `json:"context_id"`
	Pattern   string `json:"pattern"`
}

// GrepMatch is one `context.grep` hit.
type GrepMatch struct {
	Seq        int64 `json:"seq"`
	BlockIndex int   `json:"block_index"`
	Start      int   `json:"start"`
	End        int   `json:"end"`
}

// GrepResult is the `context.grep` response.
type GrepResult struct {
	Matches []GrepMatch `json:"matches"`
}

// AppendParams is `context.append` (agent plane: carries principal_token).
type AppendParams struct {
	ContextID      string `json:"context_id"`
	Role           string `json:"role"`
	Text           string `json:"text"`
	PrincipalToken string `json:"principal_token"`
}

// AppendResult is the `context.append` response.
type AppendResult struct {
	Seq int64 `json:"seq"`
}

// SendParams is `context.send` (agent plane: carries principal_token).
type SendParams struct {
	ContextID      string `json:"context_id"`
	IdempotencyKey string `json:"idempotency_key"`
	PrincipalToken string `json:"principal_token"`
}

// SendResult is the `context.send` response.
type SendResult struct {
	ReservationID string `json:"reservation_id"`
	Status        string `json:"status"`
}

// ---------------------------------------------------------------- §1.4 approvals

// ListTicketsParams is `approval.list`.
type ListTicketsParams struct {
	Status string  `json:"status,omitempty"`
	Cursor *string `json:"cursor,omitempty"`
	Limit  *int    `json:"limit,omitempty"`
}

// Ticket is one `exec_tickets` row projected for the approval card.
type Ticket struct {
	TicketID       string   `json:"ticket_id"`
	SessionID      string   `json:"session_id"`
	Op             string   `json:"op"`
	ArgsHuman      string   `json:"args_human"`
	ArgsSha256     string   `json:"args_sha256"`
	Tier           int      `json:"tier"`
	IsReversible   int      `json:"is_reversible"`
	TaintedPrivate int      `json:"tainted_private"`
	WpScopes       []string `json:"wp_scopes"`
	ExpiresAtMs    int64    `json:"expires_at_ms"`
	Intent         string   `json:"intent,omitempty"`
}

// ListTicketsResult is the `approval.list` response.
type ListTicketsResult struct {
	Items      []Ticket `json:"items"`
	NextCursor string   `json:"next_cursor,omitempty"`
	HasMore    bool     `json:"has_more"`
}

// DecideParams is `approval.decide`.
type DecideParams struct {
	TicketID          string `json:"ticket_id"`
	Decision          string `json:"decision"`
	TypedConfirmation string `json:"typed_confirmation,omitempty"`
}

// DecideResult is the `approval.decide` response.
type DecideResult struct {
	TicketID string `json:"ticket_id"`
	Status   string `json:"status"`
}

// GetGrantsParams is `session.grant.get`.
type GetGrantsParams struct {
	SessionID string `json:"session_id"`
}

// Grant is one `session_grants` row, newest last.
type Grant struct {
	GrantID          string   `json:"grant_id"`
	Class            int      `json:"class"`
	WpScopes         []string `json:"wp_scopes"`
	NetDomains       []string `json:"net_domains"`
	AllowedEndpoints []string `json:"allowed_endpoints"`
	AllowedApps      []string `json:"allowed_apps"`
}

// GrantsResult is the `session.grant.get` response.
type GrantsResult struct {
	Grants []Grant `json:"grants"`
}

// --------------------------------------------------------------------- §1.5 fs

// CatParams is `fs_cat`.
type CatParams struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id"`
}

// CatResult is the `fs_cat` response.
type CatResult struct {
	ContentBase64 string `json:"content_base64"`
	Truncated     bool   `json:"truncated"`
}

// SedRangeParams is `fs_sed_r`.
type SedRangeParams struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id"`
	StartLine  int    `json:"start_line"`
	EndLine    int    `json:"end_line"`
}

// SedRangeResult is the `fs_sed_r` response.
type SedRangeResult struct {
	Lines      []string `json:"lines"`
	TotalLines int      `json:"total_lines"`
}

// -------------------------------------------------------------------- §1.7 UI extensions

// BranchHeadParams is `branch.head`.
type BranchHeadParams struct {
	BranchID string `json:"branch_id"`
}

// BranchHeadResult is the `branch.head` response.
type BranchHeadResult struct {
	BranchID   string `json:"branch_id"`
	HeadSnapID string `json:"head_snap_id"`
	VersionSeq int64  `json:"version_seq"`
	Hlc        Hlc    `json:"hlc"`
}

// SnapshotGetParams is `snapshot.get`.
type SnapshotGetParams struct {
	SnapID string `json:"snap_id"`
}

// SnapshotGetResult is the `snapshot.get` response.
type SnapshotGetResult struct {
	SnapID         string `json:"snap_id"`
	WPID           string `json:"wp_id"`
	ParentSnapID   string `json:"parent_snap_id,omitempty"`
	RootTreeSHA256 string `json:"root_tree_sha256"`
	Hlc            Hlc    `json:"hlc"`
}

// TreeListParams is `tree.list`.
type TreeListParams struct {
	WPID       string  `json:"wp_id"`
	BaseSnapID string  `json:"base_snap_id"`
	DirPath    string  `json:"dir_path"`
	Cursor     *string `json:"cursor,omitempty"`
	Limit      *int    `json:"limit,omitempty"`
}

// TreeEntry is one `tree.list` item.
type TreeEntry struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Size       *int64 `json:"size,omitempty"`
	Exec       *bool  `json:"exec,omitempty"`
	BlobSHA256 string `json:"blob_sha256,omitempty"`
	TreeSHA256 string `json:"tree_sha256,omitempty"`
}

// TreeListResult is the `tree.list` response.
type TreeListResult struct {
	Items      []TreeEntry `json:"items"`
	NextCursor string      `json:"next_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
}

// TraceQueryParams is `trace.query`.
type TraceQueryParams struct {
	SessionID string     `json:"session_id,omitempty"`
	BranchID  string     `json:"branch_id,omitempty"`
	TimeRange *TimeRange `json:"time_range,omitempty"`
	Cursor    *string    `json:"cursor,omitempty"`
	Limit     *int       `json:"limit,omitempty"`
}

// SpanRow is one joined trace_span_starts(+ends) projection.
type SpanRow struct {
	TraceID        string          `json:"trace_id"`
	SpanID         string          `json:"span_id"`
	ParentSpanID   string          `json:"parent_span_id,omitempty"`
	Name           string          `json:"name"`
	Kind           string          `json:"kind"`
	StartTimeNs    int64           `json:"start_time_ns"`
	HlcWallMs      int64           `json:"hlc_wall_ms"`
	HlcCounter     int64           `json:"hlc_counter"`
	SessionID      string          `json:"session_id,omitempty"`
	BranchID       string          `json:"branch_id,omitempty"`
	ContextID      string          `json:"context_id,omitempty"`
	ContextSeq     *int64          `json:"context_seq,omitempty"`
	TxSeq          *int64          `json:"tx_seq,omitempty"`
	InputSnapID    string          `json:"input_snap_id,omitempty"`
	TaintedPrivate int             `json:"tainted_private"`
	StatusCode     string          `json:"status_code"`
	EndTimeNs      *int64          `json:"end_time_ns,omitempty"`
	OutputSnapID   string          `json:"output_snap_id,omitempty"`
	Attributes     json.RawMessage `json:"attributes,omitempty"`
}

// SpanEventRow is one `trace_span_events` row.
type SpanEventRow struct {
	EventID    int64           `json:"event_id"`
	SpanID     string          `json:"span_id"`
	Name       string          `json:"name"`
	TimeNs     int64           `json:"time_ns"`
	HlcWallMs  int64           `json:"hlc_wall_ms"`
	HlcCounter int64           `json:"hlc_counter"`
	Attributes json.RawMessage `json:"attributes,omitempty"`
}

// TraceQueryResult is the `trace.query` response.
type TraceQueryResult struct {
	Items      []SpanRow      `json:"items"`
	Events     []SpanEventRow `json:"events"`
	NextCursor string         `json:"next_cursor,omitempty"`
	HasMore    bool           `json:"has_more"`
}

// FsGrepParams is `fs.grep`.
type FsGrepParams struct {
	WPID       string  `json:"wp_id"`
	BaseSnapID string  `json:"base_snap_id"`
	Pattern    string  `json:"pattern"`
	PathPrefix string  `json:"path_prefix,omitempty"`
	Cursor     *string `json:"cursor,omitempty"`
	Limit      *int    `json:"limit,omitempty"`
}

// FsGrepHit is one `fs.grep` match.
type FsGrepHit struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

// FsGrepResult is the `fs.grep` response.
type FsGrepResult struct {
	Items      []FsGrepHit `json:"items"`
	NextCursor string      `json:"next_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
}

// -------------------------------------------------------------------- §1.6 meta

// MetaListParams is one of `meta.{workspaces,presets,endpoints,app_connectors}.list`.
type MetaListParams struct {
	Entity string `json:"-"`
}

// MetaUpsertParams is one of `meta.{presets,endpoints,app_connectors}.upsert` plus
// `meta.workspaces.create`; the body is the DDL column set, so it stays opaque.
type MetaUpsertParams struct {
	Entity string          `json:"-"`
	Body   json.RawMessage `json:"body"`
}

// MetaRootParams is `meta.roots.add` / `meta.roots.remove`.
type MetaRootParams struct {
	Entity string          `json:"-"`
	Body   json.RawMessage `json:"body"`
}
