package filesystem

import (
	"time"

	"reassay/codemode"
)

const maxAtoms = 64

type Atom struct {
	Stage   int      `json:"stage"`
	Cmd     string   `json:"cmd"`
	Seq     int64    `json:"seq,omitempty"`
	Changed []string `json:"changed,omitempty"`
	Exit    int      `json:"exit"`
	Skipped bool     `json:"skipped,omitempty"`
	Err     string   `json:"err,omitempty"`
}

type Provenance struct {
	Stage    int               `json:"stage"`
	Source   string            `json:"source"`
	Operator string            `json:"operator,omitempty"`
	UserID   string            `json:"user_id"`
	Effects  []codemode.Effect `json:"effects,omitempty"`
	Seq      int64             `json:"seq,omitempty"`
	Exit     int               `json:"exit"`
	Skipped  bool              `json:"skipped,omitempty"`
	Err      string            `json:"err,omitempty"`
}

type Reply struct {
	Group      string
	Output     string
	Exit       int
	Err        error
	Atoms      []Atom
	Provenance []Provenance
	Cwd        string
	Seq        int64
	Changed    []string
	Reads      []Read
	Wall       time.Duration
}
