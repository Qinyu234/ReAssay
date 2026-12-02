package gateway

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

// This file is the keyset-pagination helper pinned by api_contract.md §0: every
// list/read RPC is keyset-paginated, never offset, with a hard 200-item cap.
//
// The cursor is opaque to clients: base64url(JSON) of the last row's key tuple.
// It is signed only by obscurity of the encoding — it is NOT a capability, so a
// forged cursor can only produce a different but still-valid page boundary, never
// cross a scope. Scope enforcement stays in the backend's query.
//
// invariant: a page never returns more than MaxPageSize items, and a limit the
// caller cannot satisfy is refused before the backend is called.

// MaxPageSize is the pinned page-size cap (api_contract.md §0: "Page size cap:
// 200 items (server MUST reject larger)").
const MaxPageSize = 200

// DefaultPageSize is used when a request omits limit. Smaller than the cap so a
// naive caller never accidentally pulls a full page on every poll.
const DefaultPageSize = 50

// maxCursorBytes bounds the opaque cursor before decoding, so a huge string costs
// nothing to reject.
const maxCursorBytes = 4096

// cursorKeyField is the JSON member holding the key tuple.
const cursorKeyField = "k"

// Order names the DDL's natural sort order for a keyset scan.
type Order int

const (
	// OrderUnknown is the zero value; a paginated method must pick an order.
	OrderUnknown Order = iota
	// OrderHistory is `(hlc_wall_ms, hlc_counter, tx_seq)` — tx_log's natural order.
	OrderHistory
	// OrderSeq is `seq` — context_events' natural order.
	OrderSeq
	// OrderPath is `(path)` — tree listings.
	OrderPath
)

// String renders the order for error detail.
func (o Order) String() string {
	switch o {
	case OrderHistory:
		return "hlc_wall_ms,hlc_counter,tx_seq"
	case OrderSeq:
		return "seq"
	case OrderPath:
		return "path"
	default:
		return "unknown"
	}
}

// Page is a validated pagination request.
type Page struct {
	Limit  int
	Cursor string // raw, opaque; empty means "from the beginning"
}

// ParsePage validates limit/cursor and applies the convention's defaults.
//
// Rules, all pinned by the contract:
//   - limit absent  -> DefaultPageSize
//   - limit < 1     -> ErrInvalidParams (a zero page is a client bug, not "default")
//   - limit > 200   -> ErrPageLimitExceeded  (MUST reject, never clamp silently:
//     clamping would make `has_more` lie)
//   - cursor absent -> empty (first page)
//   - cursor malformed -> ErrInvalidCursor
func ParsePage(limit *int, cursor *string) (Page, *Error) {
	page := Page{Limit: DefaultPageSize}
	if limit != nil {
		if *limit < 1 {
			return Page{}, errorf(ErrInvalidParams, "field", "limit", "value", *limit)
		}
		if *limit > MaxPageSize {
			return Page{}, errorf(ErrPageLimitExceeded, "limit", *limit, "max", MaxPageSize)
		}
		page.Limit = *limit
	}
	if cursor != nil && *cursor != "" {
		if err := validateCursor(*cursor); err != nil {
			return Page{}, err
		}
		page.Cursor = *cursor
	}
	return page, nil
}

// validateCursor checks the cursor is a decodable key tuple of the pinned shape:
// a JSON object with exactly one member "k" holding an array of strings/numbers.
func validateCursor(cursor string) *Error {
	if len(cursor) > maxCursorBytes {
		return errorf(ErrInvalidCursor, "reason", "cursor too large")
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return errorf(ErrInvalidCursor, "reason", "cursor is not base64url")
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return errorf(ErrInvalidCursor, "reason", "cursor is not a JSON object")
	}
	if len(envelope) != 1 {
		return errorf(ErrInvalidCursor, "reason", "cursor has unexpected members")
	}
	body, ok := envelope[cursorKeyField]
	if !ok {
		return errorf(ErrInvalidCursor, "reason", "cursor is missing its key tuple")
	}
	var tuple []json.RawMessage
	if err := json.Unmarshal(body, &tuple); err != nil || len(tuple) == 0 {
		return errorf(ErrInvalidCursor, "reason", "cursor key tuple is not a non-empty array")
	}
	for _, part := range tuple {
		if !isScalarKey(part) {
			return errorf(ErrInvalidCursor, "reason", "cursor key is not a scalar")
		}
	}
	return nil
}

// isScalarKey reports whether one tuple element is a string or a number.
func isScalarKey(raw json.RawMessage) bool {
	value := strings.TrimSpace(string(raw))
	if value == "" {
		return false
	}
	switch value[0] {
	case '"':
		var s string
		return json.Unmarshal(raw, &s) == nil
	default:
		var n json.Number
		return json.Unmarshal(raw, &n) == nil
	}
}

// EncodeCursor builds the opaque cursor for a key tuple. Keys must already be the
// ordering columns in Order order; the helper does not sort them.
//
// A tuple element may be a string, an integer, or a json.Number. Anything else is
// a programming error, so it panics with the invariant named rather than emitting
// a cursor the validator will later reject.
func EncodeCursor(keys ...any) string {
	if len(keys) == 0 {
		panic("gateway: invariant violated: EncodeCursor needs at least one key")
	}
	parts := make([]json.RawMessage, 0, len(keys))
	for _, k := range keys {
		switch v := k.(type) {
		case string:
			parts = append(parts, mustJSON(v))
		case int:
			parts = append(parts, mustJSON(v))
		case int64:
			parts = append(parts, mustJSON(v))
		case json.Number:
			if _, err := strconv.ParseInt(v.String(), 10, 64); err != nil {
				panic("gateway: invariant violated: EncodeCursor key is not an integer")
			}
			parts = append(parts, json.RawMessage(v.String()))
		default:
			panic(fmt.Sprintf("gateway: invariant violated: EncodeCursor key type %T is not a keyset scalar", k))
		}
	}
	body := mustJSON(map[string]json.RawMessage{cursorKeyField: mustJSON(parts)})
	return base64.RawURLEncoding.EncodeToString(body)
}

// DecodeCursor returns the key tuple a cursor carries, as raw JSON scalars. It is
// exported for backends that bind the tuple into SQL; the gateway itself only
// validates.
func DecodeCursor(cursor string) ([]json.RawMessage, *Error) {
	if err := validateCursor(cursor); err != nil {
		return nil, err
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return nil, errorf(ErrInvalidCursor, "reason", "cursor is not base64url")
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return nil, errorf(ErrInvalidCursor, "reason", "cursor is not a JSON object")
	}
	var tuple []json.RawMessage
	if err := json.Unmarshal(envelope[cursorKeyField], &tuple); err != nil {
		return nil, errorf(ErrInvalidCursor, "reason", "cursor key tuple is malformed")
	}
	return tuple, nil
}

// NextCursor builds the cursor for the next page, or "" when there is none. This
// is the one place the "has_more implies next_cursor" invariant is enforced.
func NextCursor(hasMore bool, keys ...any) string {
	if !hasMore {
		return ""
	}
	return EncodeCursor(keys...)
}
