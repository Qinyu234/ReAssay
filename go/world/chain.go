package world

import "time"

type Pair struct {
	Forward Op `json:"forward"`
	Inverse Op `json:"inverse"`
}

type Record struct {
	Seq   int64     `json:"seq"`
	At    time.Time `json:"at"`
	Cmd   string    `json:"cmd"`
	Pairs []Pair    `json:"pairs"`

	Group string `json:"group,omitempty"`
	Stage int    `json:"stage,omitempty"`

	Call string `json:"call,omitempty"`

	Kind string `json:"kind,omitempty"`

	Actor string `json:"actor,omitempty"`
	Owner string `json:"owner,omitempty"`
	Stamp string `json:"stamp,omitempty"`

	TraceID string `json:"trace_id,omitempty"`
	SpanID  string `json:"span_id,omitempty"`

	Prev string `json:"prev,omitempty"`
	Hash string `json:"hash,omitempty"`
}

type RecordMeta struct {
	Actor   string
	Owner   string
	Stamp   string
	TraceID string
	SpanID  string
}

type Chain struct {
	path          string
	appendFailure error
}
