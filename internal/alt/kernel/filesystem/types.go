package filesystem

import (
	"encoding/json"
	"errors"

	"reassay/internal/alt/kernel/access"
	"reassay/internal/alt/kernel/clock"
)

const (
	AtomKindListDir           = "list_dir"
	AtomKindReadFile          = "read_file"
	AtomKindStat              = "stat"
	AtomKindSplice            = "splice"
	AtomKindSpliceRestore     = "splice_restore"
	AtomKindUnlinkQuarantine  = "unlink_quarantine"
	AtomKindRestoreQuarantine = "restore_quarantine"
	AtomKindMkdir             = "mkdir"
	AtomKindRmdir             = "rmdir"
	AtomKindRename            = "rename"
	AtomKindRenameBack        = "rename_back"
)

type Status string

const (
	StatusPending    Status = "pending"
	StatusRunning    Status = "running"
	StatusSucceeded  Status = "succeeded"
	StatusFailed     Status = "failed"
	StatusSkipped    Status = "skipped"
	StatusRolledBack Status = "rolled_back"
	StatusUndoFailed Status = "undo_failed"
	StatusUnresolved Status = "unresolved"
)

type Failure struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type PathState struct {
	Path   string `json:"path,omitempty"`
	Exists bool   `json:"exists"`
	Kind   string `json:"kind"`
	Size   int64  `json:"size"`
	Mode   uint32 `json:"mode"`
	SHA256 string `json:"sha256,omitempty"`
}

type Inverse struct {
	Kind             string     `json:"kind"`
	Backup           string     `json:"backup,omitempty"`
	Before           PathState  `json:"before"`
	After            PathState  `json:"after"`
	SourcePath       string     `json:"source_path,omitempty"`
	TargetPath       string     `json:"target_path,omitempty"`
	PreviousLen      int64      `json:"previous_len,omitempty"`
	Offset           int64      `json:"offset,omitempty"`
	DeleteLength     int64      `json:"delete_length,omitempty"`
	InsertSHA256     string     `json:"insert_sha256,omitempty"`
	QuarantineSHA256 string     `json:"quarantine_sha256,omitempty"`
	ExpiresAtMS      int64      `json:"expires_at_ms,omitempty"`
	TargetBefore     *PathState `json:"target_before,omitempty"`
}

type Atom struct {
	ID         string           `json:"id"`
	Kind       string           `json:"kind"`
	StageIndex int              `json:"stage_index"`
	Paths      []string         `json:"paths"`
	Status     Status           `json:"status"`
	StartedAt  *clock.Timestamp `json:"started_at,omitempty"`
	PreparedAt *clock.Timestamp `json:"prepared_at,omitempty"`
	FinishedAt *clock.Timestamp `json:"finished_at,omitempty"`
	Inverse    *Inverse         `json:"inverse,omitempty"`
	Result     json.RawMessage  `json:"result,omitempty"`
	Failure    *Failure         `json:"failure,omitempty"`
}

type Stage struct {
	Index   int      `json:"index"`
	Raw     string   `json:"raw"`
	Command string   `json:"command"`
	Status  Status   `json:"status"`
	Atoms   []Atom   `json:"atoms"`
	Failure *Failure `json:"failure,omitempty"`
}

type Operation struct {
	ID          string           `json:"id"`
	WorkspaceID string           `json:"workspace_id"`
	Source      string           `json:"source"`
	Sequence    uint64           `json:"sequence"`
	Status      Status           `json:"status"`
	StartedAt   clock.Timestamp  `json:"started_at"`
	FinishedAt  *clock.Timestamp `json:"finished_at,omitempty"`
	Stages      []Stage          `json:"stages"`
	UndoneBy    string           `json:"undone_by,omitempty"`
	UndoOf      string           `json:"undo_of,omitempty"`
	JournalSeq  uint64           `json:"journal_seq,omitempty"`
	Decision    access.Decision  `json:"decision,omitempty"`
	ReadSet     []PathState      `json:"read_set,omitempty"`
	VerifyAfter bool             `json:"verify_after"`
	Failure     *Failure         `json:"failure,omitempty"`
}

type TxResult struct {
	ID          string           `json:"id"`
	Decision    access.Decision  `json:"decision"`
	Status      Status           `json:"status"`
	ReadSet     []PathState      `json:"read_set"`
	Stages      []Stage          `json:"stages"`
	StartedAt   clock.Timestamp  `json:"started_at"`
	FinishedAt  *clock.Timestamp `json:"finished_at,omitempty"`
	UndoOf      string           `json:"undo_of,omitempty"`
	UndoneBy    string           `json:"undone_by,omitempty"`
	VerifyAfter bool             `json:"verify_after"`
	Failure     *Failure         `json:"failure,omitempty"`
}

type AtomPlan struct {
	ID              string
	Kind            string
	StageIndex      int
	Paths           []string
	SourcePath      string
	TargetPath      string
	Text            string
	Dynamic         bool
	Append          bool
	CreateOnly      bool
	Size            int64
	Truncate        bool
	Mode            uint32
	RemoveDirectory bool
	Sed             *SedInstruction
}

type StagePlan struct {
	Index    int
	Raw      string
	Commands []Command
	Atoms    []AtomPlan
}

type Plan struct {
	ID          string
	WorkspaceID string
	Source      string
	Stages      []StagePlan
	VerifyAfter bool
	Pivot       bool
	PivotLabel  string
}

type ToolRegistry struct {
	Tools map[string]bool
}

var (
	ErrNotFound       = errors.New("filesystem: not found")
	ErrForbidden      = errors.New("filesystem: forbidden")
	ErrInvalidCommand = errors.New("filesystem: invalid command")
	ErrPathUnsafe     = errors.New("filesystem: unsafe path")
	ErrTooLarge       = errors.New("filesystem: file exceeds the 8 MiB limit")
	ErrConflict       = errors.New("filesystem: conflicting path state")
	ErrUnresolved     = errors.New("filesystem: outcome unresolved")
	ErrExpired        = errors.New("filesystem: quarantine expired")
)
