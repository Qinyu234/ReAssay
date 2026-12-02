package gateway

import (
	"encoding/json"
	"testing"
)

// This file pins the keyset-pagination convention (api_contract.md §0) and the
// opaque-cursor contract. Both are pure functions, so every case is a table row;
// the cap is asserted in BOTH directions (200 accepted, 201 rejected) because a
// clamp would make has_more lie.

// TestPageLimitCap pins the 200-item cap exactly at its boundary.
func TestPageLimitCap(t *testing.T) {
	cases := []struct {
		name    string
		limit   *int
		want    int
		wantErr string
	}{
		{"absent uses the default", nil, DefaultPageSize, ""},
		{"one", ptrInt(1), 1, ""},
		{"exactly at the cap", ptrInt(MaxPageSize), MaxPageSize, ""},
		{"one over the cap", ptrInt(MaxPageSize + 1), 0, ErrPageLimitExceeded},
		{"absurdly large", ptrInt(1 << 30), 0, ErrPageLimitExceeded},
		{"zero is a client bug", ptrInt(0), 0, ErrInvalidParams},
		{"negative", ptrInt(-1), 0, ErrInvalidParams},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			page, err := ParsePage(tc.limit, nil)
			if tc.wantErr != "" {
				if err == nil {
					t.Fatalf("limit %v accepted (page %+v); want %s", derefInt(tc.limit), page, tc.wantErr)
				}
				if err.Code != tc.wantErr {
					t.Fatalf("err = %q, want %q", err.Code, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("limit %v refused: %v", derefInt(tc.limit), err)
			}
			if page.Limit != tc.want {
				t.Fatalf("limit = %d, want %d", page.Limit, tc.want)
			}
		})
	}
}

// TestCursorRoundTrip asserts a cursor minted for a key tuple decodes to exactly
// that tuple, including int64 precision (a float64 round-trip would corrupt a
// hlc_wall_ms).
func TestCursorRoundTrip(t *testing.T) {
	const big = int64(1) << 60
	cursor := EncodeCursor("branch-a", big, int64(7))
	if err := validateCursor(cursor); err != nil {
		t.Fatalf("minted cursor rejected: %v", err)
	}
	tuple, err := DecodeCursor(cursor)
	if err != nil {
		t.Fatalf("DecodeCursor: %v", err)
	}
	if len(tuple) != 3 {
		t.Fatalf("tuple length = %d, want 3", len(tuple))
	}
	var gotBig int64
	if err := json.Unmarshal(tuple[1], &gotBig); err != nil {
		t.Fatalf("tuple[1] is not an integer: %v", err)
	}
	if gotBig != big {
		t.Fatalf("int64 precision lost: %d != %d", gotBig, big)
	}
}

// TestCursorRejectionMatrix asserts every malformed cursor is a TYPED error, never
// a panic and never silently ignored (silently restarting would re-deliver a page).
func TestCursorRejectionMatrix(t *testing.T) {
	valid := EncodeCursor(int64(1))
	cases := map[string]string{
		"":                     "empty cursor is not malformed, just absent", // handled below
		"!!!!":                 "not base64url",
		"aGVsbG8":              "base64 but not JSON",
		"e30":                  "JSON object with no key member",
		"eyJrIjpbXX0":          "empty key tuple",
		"eyJrIjp7fX0":          "key is an object, not an array",
		"eyJrIjpbW11dfQ":       "nested array element",
		"eyJrIjpudWxsfQ":       "null key",
		"eyJ4IjpbMV19":         "wrong member name",
		"eyJrIjpbMV0sIngiOjJ9": "extra member",
	}
	for cursor, why := range cases {
		if cursor == "" {
			// The empty cursor means "first page" and must be accepted.
			if _, err := ParsePage(nil, ptrString("")); err != nil {
				t.Fatalf("empty cursor refused: %v", err)
			}
			continue
		}
		if cursor == valid {
			continue
		}
		if _, err := ParsePage(nil, ptrString(cursor)); err == nil {
			t.Errorf("cursor %q accepted (%s); want ErrInvalidCursor", cursor, why)
		} else if err.Code != ErrInvalidCursor {
			t.Errorf("cursor %q: err = %q, want %q (%s)", cursor, err.Code, ErrInvalidCursor, why)
		}
	}
}

// TestCursorTooLarge pins the size bound so a huge string costs nothing to refuse.
func TestCursorTooLarge(t *testing.T) {
	huge := make([]byte, maxCursorBytes+1)
	for i := range huge {
		huge[i] = 'A'
	}
	if _, err := ParsePage(nil, ptrString(string(huge))); err == nil || err.Code != ErrInvalidCursor {
		t.Fatalf("oversized cursor: err = %v, want %s", err, ErrInvalidCursor)
	}
}

// TestNextCursorOnlyWhenMore pins "has_more implies next_cursor": a false has_more
// must never carry a cursor, or a client would page forever.
func TestNextCursorOnlyWhenMore(t *testing.T) {
	if got := NextCursor(false, int64(9)); got != "" {
		t.Fatalf("has_more=false produced cursor %q", got)
	}
	if got := NextCursor(true, int64(9)); got == "" {
		t.Fatal("has_more=true produced no cursor")
	}
}

func ptrInt(n int) *int          { return &n }
func ptrString(s string) *string { return &s }

func derefInt(p *int) any {
	if p == nil {
		return nil
	}
	return *p
}
