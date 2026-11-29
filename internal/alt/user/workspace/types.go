package workspace

import (
	"errors"

	"reassay/internal/alt/kernel/clock"
	"reassay/internal/alt/kernel/filesystem"
)

type Registration struct {
	Name string `json:"name"`
	Root string `json:"root"`
}

type Workspace struct {
	ID           string          `json:"id"`
	Name         string          `json:"name"`
	Root         string          `json:"root"`
	RegisteredAt clock.Timestamp `json:"registered_at"`
}

type PathState = filesystem.PathState
type Inverse = filesystem.Inverse
type Atom = filesystem.Atom
type Stage = filesystem.Stage
type Operation = filesystem.Operation
type Status = filesystem.Status
type Failure = filesystem.Failure

type FileView struct {
	State PathState `json:"state"`
	Text  string    `json:"text,omitempty"`
}

type Eligibility struct {
	Eligible          bool   `json:"eligible"`
	Reason            string `json:"reason"`
	LatestSequence    uint64 `json:"latest_sequence"`
	OperationSequence uint64 `json:"operation_sequence"`
	Proof             string `json:"proof"`
}

type OperationPage struct {
	Items     []Operation `json:"items"`
	NextAfter uint64      `json:"next_after"`
}

type AtomTrace struct {
	OperationID string `json:"operation_id"`
	Atom        Atom   `json:"atom"`
	Sequence    uint64 `json:"sequence"`
	TurnID      string `json:"turn_id,omitempty"`
}

type FileComment struct {
	ID        string          `json:"id"`
	RelPath   string          `json:"rel_path"`
	Line      int             `json:"line"`
	Author    string          `json:"author"`
	Body      string          `json:"body"`
	CreatedAt clock.Timestamp `json:"created_at"`
}

type ReaderDocument struct {
	RelPath   string                  `json:"rel_path"`
	Analysis  filesystem.FileAnalysis `json:"analysis"`
	Traceback []AtomTrace             `json:"traceback"`
	Comments  []FileComment           `json:"comments"`
}

type workspaceProjection struct {
	Workspaces            map[string]Workspace     `json:"workspaces"`
	Operations            map[string]Operation     `json:"operations"`
	Order                 []string                 `json:"order"`
	OperationOrder        []string                 `json:"operation_order"`
	OperationsByWorkspace map[string][]string      `json:"operations_by_workspace"`
	LatestOperationSeq    uint64                   `json:"latest_operation_seq"`
	Comments              map[string][]FileComment `json:"comments"`
}

type operationStartedPayload struct {
	Operation Operation `json:"operation"`
}

type operationFinishedPayload struct {
	Operation Operation `json:"operation"`
}

type operationUndonePayload struct {
	UndoOperationID string `json:"undo_operation_id"`
}

type commentPayload struct {
	Comment FileComment `json:"comment"`
}

var (
	ErrNotFound       = filesystem.ErrNotFound
	ErrForbidden      = filesystem.ErrForbidden
	ErrInvalidRoot    = errors.New("workspace: invalid root")
	ErrInvalidInput   = errors.New("workspace: invalid input")
	ErrInvalidCommand = filesystem.ErrInvalidCommand
	ErrPathUnsafe     = filesystem.ErrPathUnsafe
	ErrTooLarge       = filesystem.ErrTooLarge
	ErrUnsupported    = errors.New("workspace: unsupported operation")
	ErrConflict       = filesystem.ErrConflict
	ErrUnresolved     = filesystem.ErrUnresolved
)
