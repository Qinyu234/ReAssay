package gateway

import (
	"bytes"
	"encoding/json"
	"time"
)

// This file pins the transport constants and the small helpers the transport files
// share, so each of those files stays about behaviour.

const (
	// contentTypeJSON is the only response content type for RPC envelopes.
	contentTypeJSON = "application/json; charset=utf-8"
	// contentTypeSSE is the SSE content type. No charset parameter: the framing is
	// UTF-8 by definition and some clients mis-parse the parameter.
	contentTypeSSE = "text/event-stream"
	// headerLastEventID is the SSE-standard reconnect header.
	headerLastEventID = "Last-Event-ID"
)

// keepaliveTick is a thin injected ticker so tests can drive the SSE loop without
// sleeping. Wrap-and-own rather than aliasing time.Ticker keeps the Stop/Chan pair
// impossible to misuse.
type keepaliveTick struct {
	C    <-chan time.Time
	stop func()
}

// Stop releases the ticker.
func (k keepaliveTick) Stop() { k.stop() }

// newKeepalive builds the production ticker (style.md §5.8: the interval is a
// value, not an ambient constant read deep in logic).
func newKeepalive(d time.Duration) keepaliveTick {
	t := time.NewTicker(d)
	return keepaliveTick{C: t.C, stop: t.Stop}
}

// decodeParamsInto unmarshals validated params into a typed DTO, rejecting unknown
// fields. This is the enforcement point for the manifest's
// additionalProperties:false: a parameter the contract does not declare is a client
// bug (ErrInvalidParams), never something to ignore.
func decodeParamsInto(params json.RawMessage, dst any) *Error {
	if len(params) == 0 {
		params = json.RawMessage("{}")
	}
	if !json.Valid(params) {
		return NewError(ErrInvalidParams, map[string]any{"reason": "params are not valid JSON"})
	}
	dec := json.NewDecoder(bytes.NewReader(params))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return NewError(ErrInvalidParams, map[string]any{"reason": "unknown or mistyped parameter"})
	}
	if dec.More() {
		return NewError(ErrInvalidParams, map[string]any{"reason": "trailing data after params"})
	}
	return nil
}
