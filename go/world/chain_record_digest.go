package world

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"time"
)

type recordDigestInput struct {
	Seq     int64     `json:"seq"`
	At      time.Time `json:"at"`
	Cmd     string    `json:"cmd"`
	Pairs   []Pair    `json:"pairs"`
	Group   string    `json:"group,omitempty"`
	Stage   int       `json:"stage,omitempty"`
	Call    string    `json:"call,omitempty"`
	Kind    string    `json:"kind,omitempty"`
	Actor   string    `json:"actor,omitempty"`
	Owner   string    `json:"owner,omitempty"`
	Stamp   string    `json:"stamp,omitempty"`
	TraceID string    `json:"trace_id,omitempty"`
	SpanID  string    `json:"span_id,omitempty"`
	Prev    string    `json:"prev,omitempty"`
}

func (r Record) digest() (string, error) {
	input, err := json.Marshal(recordDigestInput{
		Seq:     r.Seq,
		At:      r.At,
		Cmd:     r.Cmd,
		Pairs:   r.Pairs,
		Group:   r.Group,
		Stage:   r.Stage,
		Call:    r.Call,
		Kind:    r.Kind,
		Actor:   r.Actor,
		Owner:   r.Owner,
		Stamp:   r.Stamp,
		TraceID: r.TraceID,
		SpanID:  r.SpanID,
		Prev:    r.Prev,
	})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(input)
	return hex.EncodeToString(sum[:]), nil
}
