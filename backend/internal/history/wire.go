package history

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
)

const (
	wireCursorKeyField   = "k"
	wireMaxCursorBytes   = 4096
	wireHistoryKeyFields = 3
)

var (
	ErrWireInvalidParams = errors.New("history: invalid query params")

	ErrWireInvalidCursor = errors.New("history: invalid history cursor")
)

type WireHlc struct {
	WallMs  int64 `json:"wall_ms"`
	Counter int64 `json:"counter"`
}

type WireTimeRange struct {
	FromHlc *WireHlc `json:"from_hlc,omitempty"`
	ToHlc   *WireHlc `json:"to_hlc,omitempty"`
}

type WireHistoryFilter struct {
	IsReversible    *int   `json:"is_reversible,omitempty"`
	WriterPrincipal string `json:"writer_principal,omitempty"`
}

type WireQueryParams struct {
	WPID      string             `json:"wp_id"`
	BranchID  string             `json:"branch_id,omitempty"`
	TimeRange *WireTimeRange     `json:"time_range,omitempty"`
	Scope     string             `json:"scope,omitempty"`
	Filter    *WireHistoryFilter `json:"filter,omitempty"`
	Cursor    *string            `json:"cursor,omitempty"`
	Limit     *int               `json:"limit,omitempty"`
}

type WireTxLogRow struct {
	TxSeq            int64    `json:"tx_seq"`
	BranchID         string   `json:"branch_id"`
	HlcWallMs        int64    `json:"hlc_wall_ms"`
	HlcCounter       int64    `json:"hlc_counter"`
	BaseSnapID       string   `json:"base_snap_id"`
	NewSnapID        string   `json:"new_snap_id"`
	WriterPrincipal  string   `json:"writer_principal"`
	IsReversible     int      `json:"is_reversible"`
	ChangedPathCount int      `json:"changed_path_count"`
	InvocationIDs    []string `json:"invocation_ids"`
}

type WireQueryResult struct {
	Items      []WireTxLogRow `json:"items"`
	NextCursor string         `json:"next_cursor,omitempty"`
	HasMore    bool           `json:"has_more"`
}

func DecodeWireQueryParams(raw json.RawMessage) (WireQueryParams, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var p WireQueryParams
	if err := dec.Decode(&p); err != nil {
		return WireQueryParams{}, fmt.Errorf("%w: %w", ErrWireInvalidParams, err)
	}
	if p.WPID == "" {
		return WireQueryParams{}, fmt.Errorf("%w: wp_id is required", ErrWireInvalidParams)
	}
	if p.Limit != nil {
		if *p.Limit < 1 {
			return WireQueryParams{}, fmt.Errorf("%w: limit %d", ErrWireInvalidParams, *p.Limit)
		}
		if *p.Limit > MaxPageSize {
			return WireQueryParams{}, fmt.Errorf("%w: limit %d exceeds %d", ErrWireInvalidParams, *p.Limit, MaxPageSize)
		}
	}
	if p.Cursor != nil && *p.Cursor != "" {
		if _, err := DecodeWireHistoryCursor(*p.Cursor); err != nil {
			return WireQueryParams{}, err
		}
	}
	return p, nil
}

func QueryWire(rows []TxLogRow, p WireQueryParams) (WireQueryResult, error) {
	req, after, err := wireToQueryRequest(p)
	if err != nil {
		return WireQueryResult{}, err
	}
	req.After = after
	res, err := Query(rows, req)
	if err != nil {
		return WireQueryResult{}, err
	}
	out := WireQueryResult{
		HasMore: res.HasMore,
		Items:   make([]WireTxLogRow, 0, len(res.Items)),
	}
	for _, r := range res.Items {
		out.Items = append(out.Items, rowToWire(r))
	}
	if res.HasMore && len(res.Items) > 0 {
		out.NextCursor = EncodeWireHistoryCursor(res.Items[len(res.Items)-1].Key())
	}
	return out, nil
}

func wireToQueryRequest(p WireQueryParams) (QueryRequest, *Key, error) {
	req := QueryRequest{BranchID: p.BranchID}
	if p.Limit != nil {
		req.Limit = *p.Limit
	}
	if p.TimeRange != nil {
		if p.TimeRange.FromHlc != nil {
			req.From = wireHlcToHlc(*p.TimeRange.FromHlc)
		}
		if p.TimeRange.ToHlc != nil {
			req.To = wireHlcToHlc(*p.TimeRange.ToHlc)
		}
	}
	if p.Filter != nil {
		if p.Filter.IsReversible != nil {
			v := *p.Filter.IsReversible != 0
			req.Filter.IsReversible = &v
		}
		req.Filter.WriterPrincipal = p.Filter.WriterPrincipal
	}
	var after *Key
	if p.Cursor != nil && *p.Cursor != "" {
		k, err := DecodeWireHistoryCursor(*p.Cursor)
		if err != nil {
			return QueryRequest{}, nil, err
		}
		after = &k
	}
	return req, after, nil
}

func wireHlcToHlc(w WireHlc) Hlc {
	if w.WallMs < 0 {
		return Hlc{}
	}
	if w.Counter < 0 {
		return Hlc{WallMs: w.WallMs}
	}
	return Hlc{WallMs: w.WallMs, Counter: uint32(w.Counter)}
}

func rowToWire(r TxLogRow) WireTxLogRow {
	rev := 0
	if r.IsReversible {
		rev = 1
	}
	ids := r.InvocationIDs
	if ids == nil {
		ids = []string{}
	}
	return WireTxLogRow{
		TxSeq:            r.TxSeq,
		BranchID:         r.BranchID,
		HlcWallMs:        r.HlcWallMs,
		HlcCounter:       int64(r.HlcCounter),
		BaseSnapID:       r.BaseSnapID,
		NewSnapID:        r.NewSnapID,
		WriterPrincipal:  r.WriterPrincipal,
		IsReversible:     rev,
		ChangedPathCount: r.ChangedPathCount,
		InvocationIDs:    ids,
	}
}

func EncodeWireHistoryCursor(k Key) string {
	return encodeWireHistoryTuple(k.Hlc.WallMs, int64(k.Hlc.Counter), k.TxSeq)
}

func DecodeWireHistoryCursor(cursor string) (Key, error) {
	if len(cursor) > wireMaxCursorBytes {
		return Key{}, fmt.Errorf("%w: cursor too large", ErrWireInvalidCursor)
	}
	raw, err := base64.RawURLEncoding.DecodeString(cursor)
	if err != nil {
		return Key{}, fmt.Errorf("%w: not base64url", ErrWireInvalidCursor)
	}
	var envelope map[string]json.RawMessage
	if err := json.Unmarshal(raw, &envelope); err != nil {
		return Key{}, fmt.Errorf("%w: not a JSON object", ErrWireInvalidCursor)
	}
	if len(envelope) != 1 {
		return Key{}, fmt.Errorf("%w: unexpected envelope", ErrWireInvalidCursor)
	}
	body, ok := envelope[wireCursorKeyField]
	if !ok {
		return Key{}, fmt.Errorf("%w: missing key tuple", ErrWireInvalidCursor)
	}
	var tuple []json.RawMessage
	if err := json.Unmarshal(body, &tuple); err != nil || len(tuple) != wireHistoryKeyFields {
		return Key{}, fmt.Errorf("%w: tuple shape", ErrWireInvalidCursor)
	}
	wall, err := decodeWireInt64(tuple[0])
	if err != nil {
		return Key{}, fmt.Errorf("%w: wall_ms", ErrWireInvalidCursor)
	}
	counter, err := decodeWireInt64(tuple[1])
	if err != nil {
		return Key{}, fmt.Errorf("%w: hlc_counter", ErrWireInvalidCursor)
	}
	txSeq, err := decodeWireInt64(tuple[2])
	if err != nil {
		return Key{}, fmt.Errorf("%w: tx_seq", ErrWireInvalidCursor)
	}
	if wall < 0 || counter < 0 || txSeq < 0 {
		return Key{}, fmt.Errorf("%w: negative key", ErrWireInvalidCursor)
	}
	return Key{
		Hlc:   Hlc{WallMs: wall, Counter: uint32(counter)},
		TxSeq: txSeq,
	}, nil
}

func encodeWireHistoryTuple(wall, counter, txSeq int64) string {
	parts := []json.RawMessage{
		mustWireJSON(wall),
		mustWireJSON(counter),
		mustWireJSON(txSeq),
	}
	inner := mustWireJSON(parts)
	body := mustWireJSON(map[string]json.RawMessage{wireCursorKeyField: inner})
	return base64.RawURLEncoding.EncodeToString(body)
}

func decodeWireInt64(raw json.RawMessage) (int64, error) {
	var n json.Number
	if err := json.Unmarshal(raw, &n); err != nil {
		return 0, err
	}
	return strconv.ParseInt(n.String(), 10, 64)
}

func mustWireJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic("history: wire json marshal: " + err.Error())
	}
	return b
}
