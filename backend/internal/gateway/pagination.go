package gateway

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
)

const MaxPageSize = 200

const DefaultPageSize = 50

const maxCursorBytes = 4096

const cursorKeyField = "k"

type Order int

const (
	OrderUnknown Order = iota

	OrderHistory

	OrderSeq

	OrderPath
)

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

type Page struct {
	Limit  int
	Cursor string
}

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

func NextCursor(hasMore bool, keys ...any) string {
	if !hasMore {
		return ""
	}
	return EncodeCursor(keys...)
}
