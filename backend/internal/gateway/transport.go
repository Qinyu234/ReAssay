package gateway

import (
	"bytes"
	"encoding/json"
	"time"
)

const (
	contentTypeJSON = "application/json; charset=utf-8"

	contentTypeSSE = "text/event-stream"

	headerLastEventID = "Last-Event-ID"
)

type keepaliveTick struct {
	C    <-chan time.Time
	stop func()
}

func (k keepaliveTick) Stop() { k.stop() }

func newKeepalive(d time.Duration) keepaliveTick {
	t := time.NewTicker(d)
	return keepaliveTick{C: t.C, stop: t.Stop}
}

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
