package gateway

import (
	"encoding/json"
	"testing"
)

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

func TestCursorRejectionMatrix(t *testing.T) {
	valid := EncodeCursor(int64(1))
	cases := map[string]string{
		"":                     "empty cursor is not malformed, just absent",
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

func TestCursorTooLarge(t *testing.T) {
	huge := make([]byte, maxCursorBytes+1)
	for i := range huge {
		huge[i] = 'A'
	}
	if _, err := ParsePage(nil, ptrString(string(huge))); err == nil || err.Code != ErrInvalidCursor {
		t.Fatalf("oversized cursor: err = %v, want %s", err, ErrInvalidCursor)
	}
}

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
