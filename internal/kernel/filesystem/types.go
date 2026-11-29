package filesystem

import (
	"encoding/json"
	"errors"

	"reassay/internal/kernel/clock"
)

const (
	AtomKindListDir    = "list_dir"
	AtomKindReadFile   = "read_file"
	AtomKindStat       = "stat"
	AtomKindMkdir      = "mkdir"
	AtomKindWriteFile  = "write_file"
	AtomKindAppendFile = "append_file"
	AtomKindRemoveFile = "remove_file"
	AtomKindMoveFile   = "move_file"
	AtomKindCopyFile   = "copy_file"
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
	Exists bool   `json:"exists"`
	Kind   string `json:"kind"`
	Size   int64  `json:"size"`
	Mode   uint32 `json:"mode"`
	SHA256 string `json:"sha256,omitempty"`
}

type Inverse struct {
	Kind        string    `json:"kind"`
	Backup      string    `json:"backup,omitempty"`
	Before      PathState `json:"before"`
	After       PathState `json:"after"`
	SourcePath  string    `json:"source_path,omitempty"`
	TargetPath  string    `json:"target_path,omitempty"`
	PreviousLen int64     `json:"previous_len,omitempty"`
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
}

var (
	ErrNotFound       = errors.New("workspace: not found")
	ErrForbidden      = errors.New("workspace: forbidden")
	ErrInvalidRoot    = errors.New("workspace: invalid root")
	ErrInvalidCommand = errors.New("workspace: invalid command")
	ErrPathUnsafe     = errors.New("workspace: unsafe path")
	ErrTooLarge       = errors.New("workspace: file exceeds the 8 MiB limit")
	ErrUnsupported    = errors.New("workspace: unsupported operation")
	ErrConflict       = errors.New("workspace: conflicting path state")
	ErrUnresolved     = errors.New("workspace: outcome unresolved")
)
