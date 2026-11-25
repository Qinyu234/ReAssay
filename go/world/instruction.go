package world

import "errors"

var ErrNoHidden = errors.New("no hidden pre-image to restore")

var ErrHiddenDigestMismatch = errors.New("hidden pre-image does not match the recorded digest")

var ErrUnverifiedRmUndo = errors.New("rm_undo has no recorded pre-image digest")

type Op struct {
	Kind    Kind   `json:"kind"`
	Path    string `json:"path,omitempty"`
	Src     string `json:"src,omitempty"`
	Dst     string `json:"dst,omitempty"`
	From    uint64 `json:"from,omitempty"`
	To      uint64 `json:"to,omitempty"`
	After   uint64 `json:"after,omitempty"`
	Hint    uint64 `json:"hint,omitempty"`
	Off     uint64 `json:"off,omitempty"`
	Drop    uint64 `json:"drop,omitempty"`
	Content []byte `json:"content,omitempty"`
	Pre     []byte `json:"pre,omitempty"`
	Post    []byte `json:"post,omitempty"`
	Anchor  []byte `json:"anchor,omitempty"`
	Note    string `json:"note,omitempty"`
}
