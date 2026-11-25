package codemode

import "reassay/world"

type Effect struct {
	Kind world.Kind `json:"kind"`
	Path string     `json:"path,omitempty"`
	Src  string     `json:"src,omitempty"`
	Dst  string     `json:"dst,omitempty"`
}

type Stage struct {
	Index    int      `json:"index"`
	Line     string   `json:"line"`
	Source   string   `json:"source"`
	Operator string   `json:"operator,omitempty"`
	UserID   string   `json:"user_id"`
	Writes   bool     `json:"writes"`
	Effects  []Effect `json:"effects,omitempty"`
}

type Program struct {
	userID string
	source string
	digest string
	stages []Stage
}
