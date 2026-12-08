package gateway

import (
	"encoding/json"

	historypkg "github.com/reassay/reassay/internal/history"
)

type ListRootsParams struct {
	WPID string `json:"wp_id"`
}

type Root struct {
	MountPath    string `json:"mount_path"`
	HostPath     string `json:"host_path"`
	IsPrivate    int    `json:"is_private"`
	Live         bool   `json:"live"`
	CopyOfSnapID string `json:"copy_of_snap_id,omitempty"`
}

type ListRootsResult struct {
	Roots []Root `json:"roots"`
}

type Hlc struct {
	WallMs  int64 `json:"wall_ms"`
	Counter int64 `json:"counter"`
}

type TimeRange struct {
	FromHlc *Hlc `json:"from_hlc,omitempty"`
	ToHlc   *Hlc `json:"to_hlc,omitempty"`
}

type HistoryFilter struct {
	IsReversible    *int   `json:"is_reversible,omitempty"`
	WriterPrincipal string `json:"writer_principal,omitempty"`
}

type RecordIrreversibleParams struct {
	WPID          string   `json:"wp_id"`
	BranchID      string   `json:"branch_id"`
	BaseSnapID    string   `json:"base_snap_id"`
	Descriptor    string   `json:"descriptor"`
	InvocationIDs []string `json:"invocation_ids,omitempty"`
}

type RecordIrreversibleResult struct {
	NewSnapID string `json:"new_snap_id"`
	TxSeq     int64  `json:"tx_seq"`
	Hlc       Hlc    `json:"hlc"`
}

type ReadTimeParams struct {
	WPID     string `json:"wp_id"`
	BranchID string `json:"branch_id"`
	At       *Hlc   `json:"at_hlc,omitempty"`
}

type ReadTimeResult struct {
	BranchID string `json:"branch_id"`
	SnapID   string `json:"snap_id"`
	TxSeq    int64  `json:"tx_seq"`
	Hlc      Hlc    `json:"hlc"`
}

type QueryParams struct {
	WPID      string         `json:"wp_id"`
	BranchID  string         `json:"branch_id,omitempty"`
	TimeRange *TimeRange     `json:"time_range,omitempty"`
	Scope     string         `json:"scope,omitempty"`
	Filter    *HistoryFilter `json:"filter,omitempty"`
	Cursor    *string        `json:"cursor,omitempty"`
	Limit     *int           `json:"limit,omitempty"`
}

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

type QueryResult struct {
	Items      []TxLogRow `json:"items"`
	NextCursor string     `json:"next_cursor,omitempty"`
	HasMore    bool       `json:"has_more"`
}

type DiffObject struct {
	Kind string `json:"kind"`
	Ref  string `json:"ref"`
}

type SnapRef struct {
	SnapID string `json:"snap_id,omitempty"`
	Hlc    *Hlc   `json:"hlc,omitempty"`
}

type DiffParams struct {
	Object DiffObject `json:"object"`
	A      SnapRef    `json:"a"`
	B      SnapRef    `json:"b"`
}

type Hunk struct {
	OldStart int      `json:"old_start"`
	OldLines int      `json:"old_lines"`
	NewStart int      `json:"new_start"`
	NewLines int      `json:"new_lines"`
	Lines    []string `json:"lines"`
}

type ChangedPath struct {
	Path  string `json:"path"`
	Kind  string `json:"kind"`
	Hunks []Hunk `json:"hunks,omitempty"`
}

type DiffResult struct {
	ChangedPaths []ChangedPath `json:"changed_paths"`
}

type ReplayParams struct {
	Scope DiffObject `json:"scope"`
	TA    SnapRef    `json:"t_a"`
	TB    SnapRef    `json:"t_b"`
	Mode  string     `json:"mode"`
}

type ReplayResult struct {
	Mode         string                    `json:"mode"`
	Scope        DiffObject                `json:"scope"`
	FromSnapID   string                    `json:"from_snap_id"`
	ToSnapID     string                    `json:"to_snap_id"`
	Transactions []historypkg.WireTxLogRow `json:"transactions"`
	ChangedPaths []ChangedPath             `json:"changed_paths"`
	NextCursor   string                    `json:"next_cursor,omitempty"`
	HasMore      bool                      `json:"has_more"`
}

type ReconstructParams struct {
	SnapID string `json:"snap_id"`
	Path   string `json:"path,omitempty"`
}

type ReconstructedFile struct {
	ContentBase64 string `json:"content_base64"`
	Truncated     bool   `json:"truncated"`
}

type ReconstructResult struct {
	SnapID string             `json:"snap_id"`
	Tree   json.RawMessage    `json:"tree,omitempty"`
	File   *ReconstructedFile `json:"file,omitempty"`
}

type ForkParams struct {
	SnapID          string `json:"snap_id"`
	TargetMountPath string `json:"target_mount_path"`
	PrincipalToken  string `json:"principal_token"`
}

type ForkResult struct {
	BranchID    string `json:"branch_id"`
	CopyMountID string `json:"copy_mount_id"`
	NewSnapID   string `json:"new_snap_id"`
}

type RollbackTarget struct {
	TxSeq *int64 `json:"tx_seq,omitempty"`
	Hlc   *Hlc   `json:"hlc,omitempty"`
}

type RollbackParams struct {
	Object            DiffObject     `json:"object"`
	Target            RollbackTarget `json:"target"`
	PrincipalToken    string         `json:"principal_token"`
	TypedConfirmation string         `json:"typed_confirmation,omitempty"`
}

type RollbackResult struct {
	NewSnapID           string     `json:"new_snap_id"`
	CrossedIrreversible []TxLogRow `json:"crossed_irreversible"`
}

type ListBranchesParams struct {
	WPID string `json:"wp_id"`
}

type Branch struct {
	BranchID       string `json:"branch_id"`
	ParentBranchID string `json:"parent_branch_id,omitempty"`
	HeadSnapID     string `json:"head_snap_id"`
	ForkSnapID     string `json:"fork_snap_id,omitempty"`
	VersionSeq     int64  `json:"version_seq"`
}

type ListBranchesResult struct {
	Branches []Branch `json:"branches"`
}

type PresetParams struct {
	PrincipalToken string          `json:"principal_token"`
	SessionID      string          `json:"session_id,omitempty"`
	BaseSnapID     string          `json:"base_snap_id,omitempty"`
	Op             string          `json:"op"`
	Name           string          `json:"name,omitempty"`
	Arguments      json.RawMessage `json:"arguments"`
	CallID         string          `json:"call_id,omitempty"`
}

type PresetResult struct {
	Output any `json:"output"`
}

type SessionCreateParams struct {
	WPID             string          `json:"wp_id"`
	BranchID         string          `json:"branch_id"`
	PresetID         string          `json:"preset_id"`
	GrantID          string          `json:"grant_id"`
	ModelSpec        json.RawMessage `json:"model_spec"`
	ParentSessionID  string          `json:"parent_session_id,omitempty"`
	TaskContractJSON json.RawMessage `json:"task_contract_json,omitempty"`
	ContextID        string          `json:"context_id,omitempty"`
}

type SessionCreateResult struct {
	SessionID       string `json:"session_id"`
	ActiveContextID string `json:"active_context_id"`
}

type ListSessionsParams struct {
	WPID      string  `json:"wp_id,omitempty"`
	WaitState string  `json:"wait_state,omitempty"`
	Cursor    *string `json:"cursor,omitempty"`
	Limit     *int    `json:"limit,omitempty"`
}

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

type ListSessionsResult struct {
	Items      []SessionRow `json:"items"`
	NextCursor string       `json:"next_cursor,omitempty"`
	HasMore    bool         `json:"has_more"`
}

type GetSessionParams struct {
	SessionID string `json:"session_id"`
}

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

type SessionEntry struct {
	SessionID   string          `json:"session_id"`
	SessionSeq  int64           `json:"session_seq"`
	ContextID   string          `json:"context_id,omitempty"`
	FromSeq     *int64          `json:"from_seq,omitempty"`
	ToSeq       *int64          `json:"to_seq,omitempty"`
	Kind        string          `json:"kind"`
	Label       *string         `json:"label,omitempty"`
	CreatedAtMs int64           `json:"created_at_ms"`
	Provenance  json.RawMessage `json:"provenance_json"`
}

type SessionAppendParams struct {
	SessionID  string          `json:"session_id"`
	ContextID  string          `json:"context_id,omitempty"`
	FromSeq    *int64          `json:"from_seq,omitempty"`
	ToSeq      *int64          `json:"to_seq,omitempty"`
	Kind       string          `json:"kind"`
	Label      *string         `json:"label,omitempty"`
	Provenance json.RawMessage `json:"provenance_json,omitempty"`
}

type SessionAppendResult struct {
	SessionSeq int64 `json:"session_seq"`
}

type SessionReadParams struct {
	SessionID string  `json:"session_id"`
	From      int64   `json:"from,omitempty"`
	Cursor    *string `json:"cursor,omitempty"`
	Limit     *int    `json:"limit,omitempty"`
}

type SessionReadResult struct {
	Items      []SessionEntry `json:"items"`
	NextCursor string         `json:"next_cursor,omitempty"`
	HasMore    bool           `json:"has_more"`
}

type SessionGrepParams struct {
	SessionID string  `json:"session_id"`
	Pattern   string  `json:"pattern"`
	Cursor    *string `json:"cursor,omitempty"`
	Limit     *int    `json:"limit,omitempty"`
}

type SessionGrepResult struct {
	Items      []SessionEntry `json:"items"`
	NextCursor string         `json:"next_cursor,omitempty"`
	HasMore    bool           `json:"has_more"`
}

type SessionGlobParams struct {
	SessionID string  `json:"session_id"`
	Pattern   string  `json:"pattern"`
	Cursor    *string `json:"cursor,omitempty"`
	Limit     *int    `json:"limit,omitempty"`
}

type SessionGlobResult struct {
	Items      []SessionEntry `json:"items"`
	NextCursor string         `json:"next_cursor,omitempty"`
	HasMore    bool           `json:"has_more"`
}

type SessionArchiveParams struct {
	SessionID string `json:"session_id"`
}

type SessionArchiveResult struct {
	SessionSeq int64 `json:"session_seq"`
}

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

type ContextEvent struct {
	Seq          int64          `json:"seq"`
	Role         string         `json:"role"`
	Blocks       []ContentBlock `json:"blocks"`
	InputSnapID  string         `json:"input_snap_id,omitempty"`
	OutputSnapID string         `json:"output_snap_id,omitempty"`
	TurnID       string         `json:"turn_id"`
}

type ReadParams struct {
	ContextID string  `json:"context_id"`
	FromSeq   *int64  `json:"from_seq,omitempty"`
	ToSeq     *int64  `json:"to_seq,omitempty"`
	Cursor    *string `json:"cursor,omitempty"`
	Limit     *int    `json:"limit,omitempty"`
}

type ReadResult struct {
	Items       []ContextEvent `json:"items"`
	NextCursor  string         `json:"next_cursor,omitempty"`
	HasMore     bool           `json:"has_more"`
	BoundarySeq int64          `json:"boundary_seq"`
}

type GrepParams struct {
	ContextID string  `json:"context_id"`
	Pattern   string  `json:"pattern"`
	Cursor    *string `json:"cursor,omitempty"`
	Limit     *int    `json:"limit,omitempty"`
}

type GrepMatch struct {
	Seq        int64 `json:"seq"`
	BlockIndex int   `json:"block_index"`
	Start      int   `json:"start"`
	End        int   `json:"end"`
}

type GrepResult struct {
	Matches    []GrepMatch `json:"matches"`
	NextCursor string      `json:"next_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
}

type AppendParams struct {
	ContextID      string `json:"context_id"`
	ExpectedSeq    *int64 `json:"expected_seq,omitempty"`
	Role           string `json:"role"`
	Text           string `json:"text"`
	PrincipalToken string `json:"principal_token"`
}

type AppendResult struct {
	Seq int64 `json:"seq"`
}

type ContextCreateParams struct {
	PresetID string `json:"preset_id"`
}

type ContextCreateResult struct {
	ContextID string `json:"context_id"`
}

type ContextArchiveParams struct {
	ContextID string `json:"context_id"`
}

type ContextArchiveResult struct {
	Seq int64 `json:"seq"`
}

type SendParams struct {
	ContextID      string          `json:"context_id"`
	ExpectedSeq    *int64          `json:"expected_seq,omitempty"`
	IdempotencyKey string          `json:"idempotency_key"`
	ModelSpec      json.RawMessage `json:"model_spec,omitempty"`
	PrincipalToken string          `json:"principal_token"`
}

type SendResult struct {
	ReservationID string `json:"reservation_id"`
	Status        string `json:"status"`
}

type ListTicketsParams struct {
	Status string  `json:"status,omitempty"`
	Cursor *string `json:"cursor,omitempty"`
	Limit  *int    `json:"limit,omitempty"`
}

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

type ListTicketsResult struct {
	Items      []Ticket `json:"items"`
	NextCursor string   `json:"next_cursor,omitempty"`
	HasMore    bool     `json:"has_more"`
}

type DecideParams struct {
	TicketID          string `json:"ticket_id"`
	Decision          string `json:"decision"`
	TypedConfirmation string `json:"typed_confirmation,omitempty"`
}

type DecideResult struct {
	TicketID string `json:"ticket_id"`
	Status   string `json:"status"`
}

type GetGrantsParams struct {
	SessionID string `json:"session_id"`
}

type Grant struct {
	GrantID          string   `json:"grant_id"`
	Class            int      `json:"class"`
	WpScopes         []string `json:"wp_scopes"`
	NetDomains       []string `json:"net_domains"`
	AllowedEndpoints []string `json:"allowed_endpoints"`
	AllowedApps      []string `json:"allowed_apps"`
}

type GrantsResult struct {
	Grants []Grant `json:"grants"`
}

type CatParams struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id"`
}

type CatResult struct {
	ContentBase64 string `json:"content_base64"`
	Truncated     bool   `json:"truncated"`
}

type SedRangeParams struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id"`
	StartLine  int    `json:"start_line"`
	EndLine    int    `json:"end_line"`
}

type SedRangeResult struct {
	Lines      []string `json:"lines"`
	TotalLines int      `json:"total_lines"`
}

type BranchHeadParams struct {
	BranchID string `json:"branch_id"`
}

type BranchHeadResult struct {
	BranchID   string `json:"branch_id"`
	HeadSnapID string `json:"head_snap_id"`
	VersionSeq int64  `json:"version_seq"`
	Hlc        Hlc    `json:"hlc"`
}

type SnapshotGetParams struct {
	SnapID string `json:"snap_id"`
}

type SnapshotGetResult struct {
	SnapID         string `json:"snap_id"`
	WPID           string `json:"wp_id"`
	ParentSnapID   string `json:"parent_snap_id,omitempty"`
	RootTreeSHA256 string `json:"root_tree_sha256"`
	Hlc            Hlc    `json:"hlc"`
}

type TreeListParams struct {
	WPID       string  `json:"wp_id"`
	BaseSnapID string  `json:"base_snap_id"`
	DirPath    string  `json:"dir_path"`
	Cursor     *string `json:"cursor,omitempty"`
	Limit      *int    `json:"limit,omitempty"`
}

type TreeEntry struct {
	Path       string `json:"path"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	Size       *int64 `json:"size,omitempty"`
	Exec       *bool  `json:"exec,omitempty"`
	BlobSHA256 string `json:"blob_sha256,omitempty"`
	TreeSHA256 string `json:"tree_sha256,omitempty"`
}

type TreeListResult struct {
	Items      []TreeEntry `json:"items"`
	NextCursor string      `json:"next_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
}

type TraceQueryParams struct {
	SessionID string     `json:"session_id,omitempty"`
	BranchID  string     `json:"branch_id,omitempty"`
	TimeRange *TimeRange `json:"time_range,omitempty"`
	Cursor    *string    `json:"cursor,omitempty"`
	Limit     *int       `json:"limit,omitempty"`
}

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

type SpanEventRow struct {
	EventID    int64           `json:"event_id"`
	SpanID     string          `json:"span_id"`
	Name       string          `json:"name"`
	TimeNs     int64           `json:"time_ns"`
	HlcWallMs  int64           `json:"hlc_wall_ms"`
	HlcCounter int64           `json:"hlc_counter"`
	Attributes json.RawMessage `json:"attributes,omitempty"`
}

type TraceQueryResult struct {
	Items      []SpanRow      `json:"items"`
	Events     []SpanEventRow `json:"events"`
	NextCursor string         `json:"next_cursor,omitempty"`
	HasMore    bool           `json:"has_more"`
}

type FsGrepParams struct {
	WPID       string  `json:"wp_id"`
	BaseSnapID string  `json:"base_snap_id"`
	Pattern    string  `json:"pattern"`
	PathPrefix string  `json:"path_prefix,omitempty"`
	Cursor     *string `json:"cursor,omitempty"`
	Limit      *int    `json:"limit,omitempty"`
}

type FsGrepHit struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
}

type FsGrepResult struct {
	Items      []FsGrepHit `json:"items"`
	NextCursor string      `json:"next_cursor,omitempty"`
	HasMore    bool        `json:"has_more"`
}

type MetaListParams struct {
	Entity string `json:"-"`
}

type MetaUpsertParams struct {
	Entity string          `json:"-"`
	Body   json.RawMessage `json:"body"`
}

type MetaRootParams struct {
	Entity string          `json:"-"`
	Body   json.RawMessage `json:"body"`
}
