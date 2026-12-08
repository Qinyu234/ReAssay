package history

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"testing"
)

func TestWireQueryRoundTripMatchesPureQuery(t *testing.T) {
	rows := sampleHistoryRows()
	limit := 2
	cursor := ""
	var all []WireTxLogRow
	for pages := 0; pages < 20; pages++ {
		var cur *string
		if cursor != "" {
			cur = &cursor
		}
		res, err := QueryWire(rows, WireQueryParams{
			WPID: "w1", Limit: &limit, Cursor: cur,
		})
		if err != nil {
			t.Fatalf("page %d: %v", pages, err)
		}
		all = append(all, res.Items...)
		if !res.HasMore {
			break
		}
		if res.NextCursor == "" {
			t.Fatal("has_more without next_cursor")
		}
		cursor = res.NextCursor
	}
	if len(all) != len(rows) {
		t.Fatalf("got %d rows via wire, want %d", len(all), len(rows))
	}
}

func TestDecodeWireQueryParamsRejectsUnknownFields(t *testing.T) {
	_, err := DecodeWireQueryParams(json.RawMessage(`{"wp_id":"w","extra":1}`))
	if !errors.Is(err, ErrWireInvalidParams) {
		t.Fatalf("err = %v, want ErrWireInvalidParams", err)
	}
}

func TestWireHistoryCursorRoundTrip(t *testing.T) {
	want := Key{Hlc: Hlc{WallMs: 1_700_000_000_123, Counter: 2}, TxSeq: 99}
	enc := EncodeWireHistoryCursor(want)
	got, err := DecodeWireHistoryCursor(enc)
	if err != nil {
		t.Fatalf("DecodeWireHistoryCursor: %v", err)
	}
	if got.Compare(want) != 0 {
		t.Fatalf("round trip = %+v, want %+v", got, want)
	}
}

func TestQueryWireEmitsGatewayCursorShape(t *testing.T) {
	rows := []TxLogRow{
		{TxSeq: 1, BranchID: "main", HlcWallMs: 100, HlcCounter: 0, IsReversible: true},
		{TxSeq: 2, BranchID: "main", HlcWallMs: 200, HlcCounter: 0, IsReversible: true},
	}
	limit := 1
	res, err := QueryWire(rows, WireQueryParams{WPID: "w", Limit: &limit})
	if err != nil {
		t.Fatal(err)
	}
	if !res.HasMore || res.NextCursor == "" {
		t.Fatal("want paginated cursor")
	}
	var envelope map[string]json.RawMessage
	raw, err := decodeB64URL(res.NextCursor)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatal(err)
	}
	if _, ok := envelope["k"]; !ok {
		t.Fatalf("cursor %q missing k tuple", res.NextCursor)
	}
}

func sampleHistoryRows() []TxLogRow {
	out := make([]TxLogRow, 0, 5)
	for i := int64(1); i <= 5; i++ {
		out = append(out, TxLogRow{
			TxSeq: i, BranchID: "main", HlcWallMs: 1000 + i, HlcCounter: 0,
			BaseSnapID: "s0", NewSnapID: "s1", WriterPrincipal: "p", IsReversible: true,
		})
	}
	return out
}

func decodeB64URL(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}
