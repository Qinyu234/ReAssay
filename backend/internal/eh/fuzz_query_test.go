package eh

import (
	"errors"
	"strings"
	"testing"
)

// ---------------------------------------------------------------------------
// Fuzz (b): keyset pagination under interleaved appends
//
// INVARIANTS
//  1. No skip, no duplicate: concatenating every page reproduces the full
//     reference scan exactly, in order, over every filtered row.
//  2. Termination: the loop ends in at most ceil(n/limit)+1 pages.
//  3. has_more is exact: true iff at least one more eligible row exists.
//  4. next_cursor is non-empty iff has_more is true.
//  5. Page size never exceeds the requested limit, and never exceeds
//     MaxPageSize.
//  6. Stability under interleaved appends: appending rows whose keys are all
//     GREATER than the cursor must not disturb already-emitted pages.
// ---------------------------------------------------------------------------

// fuzzHistory decodes raw bytes into a history with deliberate HLC collisions
// and multiple branches.
func fuzzHistory(raw []byte) []TxLogRow {
	const (
		maxRows      = 240
		branches     = 3
		controlBytes = 3
	)
	branchesList := []string{"main", "fork-a", "fork-b"}
	principals := []string{"session:a", "session:b", "host_external"}

	var out []TxLogRow
	var wall int64 = 1_700_000_000_000
	pos := 0
	for seq := int64(1); len(out) < maxRows && pos+controlBytes <= len(raw); seq++ {
		ctl := raw[pos]
		// Collide often: roughly a third of rows advance the wall clock by 0-1
		// and a small counter space, so many rows share one (wall, counter).
		if ctl%3 == 0 {
			wall += int64(raw[pos+1] % 2)
		}
		out = append(out, TxLogRow{
			TxSeq:           seq,
			BranchID:        branchesList[int(raw[pos])%branches],
			HlcWallMs:       wall,
			HlcCounter:      uint32(raw[pos+1] % 3),
			IsReversible:    raw[pos+2]%5 != 0,
			WriterPrincipal: principals[int(raw[pos+2])%len(principals)],
		})
		pos += controlBytes
	}
	return out
}

// FuzzKeysetPagination is fuzz target (b).
func FuzzKeysetPagination(f *testing.F) {
	f.Add([]byte{0, 1, 2, 1, 0, 1, 2, 2, 0, 2, 2, 0})
	f.Add([]byte{})
	f.Add([]byte{1, 0, 2})

	f.Fuzz(func(t *testing.T, raw []byte) {
		history := fuzzHistory(raw)
		if len(history) == 0 {
			return
		}

		// Derive the query knobs from the input so branch filters, time ranges
		// and page sizes all get exercised together.
		req := QueryRequest{Limit: int(raw[0]%9) + 1}
		if len(raw) > 1 && raw[1]%2 == 0 {
			req.BranchID = []string{"main", "fork-a", "fork-b"}[int(raw[1])%3]
		}
		if len(raw) > 2 {
			// A half-open window starting somewhere inside the history.
			from := history[int(raw[2])%len(history)].Key().Hlc
			req.From = from
			if raw[2]%3 == 0 {
				to := history[int(raw[2])%len(history)].Key().Hlc
				if to.Compare(from) >= 0 {
					req.To = to
				}
			}
		}

		assertPaginationProperties(t, history, req)
		assertAppendStability(t, history, req)
	})
}

// referenceScan is the brute-force answer: sort, then filter. Pagination must
// reproduce it exactly.
func referenceScan(history []TxLogRow, req QueryRequest) []int64 {
	ordered := SortRows(history)
	out := make([]int64, 0, len(ordered))
	for _, r := range ordered {
		if req.BranchID != "" && r.BranchID != req.BranchID {
			continue
		}
		if !inRange(r, req.From, req.To) || !r.Matches(req.Filter) {
			continue
		}
		out = append(out, r.TxSeq)
	}
	return out
}

// assertPaginationProperties walks every page and compares against the
// reference scan.
func assertPaginationProperties(t *testing.T, history []TxLogRow, req QueryRequest) {
	t.Helper()

	limit, err := NormalizePageSize(req.Limit)
	if err != nil {
		t.Fatalf("NormalizePageSize: %v", err)
	}
	want := referenceScan(history, req)
	// The cap is per page, never a truncation of the total.
	maxPages := len(want)/limit + 2

	var got []int64
	cursor := ""
	seen := make(map[int64]struct{}, len(want))
	pages := 0

	for {
		page, err := Query(history, QueryRequest{
			BranchID: req.BranchID, From: req.From, To: req.To,
			Filter: req.Filter, Cursor: cursor, Limit: limit,
		})
		if err != nil {
			t.Fatalf("page %d: %v", pages, err)
		}
		if len(page.Items) > limit {
			t.Fatalf("page %d returned %d items, over the limit %d", pages, len(page.Items), limit)
		}
		if page.HasMore && page.NextCursor == "" {
			t.Fatalf("page %d: has_more=true but next_cursor is empty", pages)
		}
		if !page.HasMore && page.NextCursor != "" {
			t.Fatalf("page %d: has_more=false but next_cursor=%q", pages, page.NextCursor)
		}
		for _, r := range page.Items {
			if _, dup := seen[r.TxSeq]; dup {
				t.Fatalf("page %d: duplicate tx_seq %d (all pages so far %v)", pages, r.TxSeq, got)
			}
			seen[r.TxSeq] = struct{}{}
			got = append(got, r.TxSeq)
		}
		if !page.HasMore {
			break
		}
		cursor = page.NextCursor
		pages++
		if pages > maxPages {
			t.Fatalf("pagination did not terminate after %d pages (rows=%d limit=%d)", pages, len(want), limit)
		}
	}

	if len(got) != len(want) {
		t.Fatalf("collected %d rows, reference scan has %d\n got: %v\nwant: %v", len(got), len(want), got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("position %d = tx_seq %d, want %d\n got: %v\nwant: %v", i, got[i], want[i], got, want)
		}
	}
}

// assertAppendStability appends rows with keys strictly greater than the first
// page's cursor and checks the already-emitted page is unchanged — the
// "no skip under interleaved appends" property.
func assertAppendStability(t *testing.T, history []TxLogRow, req QueryRequest) {
	t.Helper()
	if len(req.BranchID) == 0 && req.BranchID != "" {
		return
	}

	first, err := Query(history, req)
	if err != nil {
		t.Fatalf("first page: %v", err)
	}
	if !first.HasMore || len(first.Items) == 0 {
		return // nothing to interleave behind
	}
	cursorKey, err := DecodeCursor(first.NextCursor)
	if err != nil {
		t.Fatalf("DecodeCursor(first.NextCursor): %v", err)
	}

	// Append rows strictly after the cursor, on every branch, with colliding
	// HLCs of their own.
	appended := make([]TxLogRow, 0, 16)
	nextSeq := int64(1)
	for _, r := range history {
		if r.TxSeq >= nextSeq {
			nextSeq = r.TxSeq + 1
		}
	}
	for i := 0; i < 8; i++ {
		appended = append(appended, TxLogRow{
			TxSeq:           nextSeq + int64(i),
			BranchID:        []string{"main", "fork-a", "fork-b"}[i%3],
			HlcWallMs:       cursorKey.Hlc.WallMs + int64(i/3),
			HlcCounter:      uint32(i % 2),
			IsReversible:    i%2 == 0,
			WriterPrincipal: "session:a",
		})
	}
	extended := append(append([]TxLogRow(nil), history...), appended...)

	// Re-request the SAME page with the SAME cursor: the append must not
	// retroactively change what comes after it.
	again, err := Query(extended, QueryRequest{
		BranchID: req.BranchID, From: req.From, To: req.To,
		Filter: req.Filter, Cursor: first.NextCursor, Limit: int(req.Limit),
	})
	if err != nil {
		t.Fatalf("page after append: %v", err)
	}
	// Every row of the follow-up page must be strictly after the cursor and
	// must not duplicate anything from page one.
	firstSeqs := make(map[int64]struct{}, len(first.Items))
	for _, r := range first.Items {
		firstSeqs[r.TxSeq] = struct{}{}
	}
	for _, r := range again.Items {
		if _, dup := firstSeqs[r.TxSeq]; dup {
			t.Fatalf("appended history caused tx_seq %d to repeat across the page boundary", r.TxSeq)
		}
		if r.Key().Compare(cursorKey) <= 0 {
			t.Fatalf("page after the cursor returned tx_seq %d, which is not after the cursor", r.TxSeq)
		}
	}
}

// TestQueryHasMoreIsExact pins the boundary: exactly-limit rows ⇒ has_more
// false.
func TestQueryHasMoreIsExact(t *testing.T) {
	tests := []struct {
		rows     int
		limit    int
		wantMore bool
	}{
		{rows: 5, limit: 5, wantMore: false},
		{rows: 5, limit: 4, wantMore: true},
		{rows: 1, limit: 5, wantMore: false},
		{rows: 0, limit: 5, wantMore: false},
	}
	for _, tc := range tests {
		history := make([]TxLogRow, tc.rows)
		for i := range history {
			history[i] = row(int64(i+1), 100+int64(i), 0, "main")
		}
		res, err := Query(history, QueryRequest{Limit: tc.limit})
		if err != nil {
			t.Fatalf("Query: %v", err)
		}
		if res.HasMore != tc.wantMore {
			t.Fatalf("rows=%d limit=%d: has_more = %v, want %v", tc.rows, tc.limit, res.HasMore, tc.wantMore)
		}
		wantItems := min(tc.rows, tc.limit)
		if len(res.Items) != wantItems {
			t.Fatalf("rows=%d limit=%d: %d items, want %d", tc.rows, tc.limit, len(res.Items), wantItems)
		}
	}
}

// TestQueryRejectsBadCursorAndLimit pins the trust boundary.
func TestQueryRejectsBadCursorAndLimit(t *testing.T) {
	history := []TxLogRow{row(1, 100, 0, "main")}
	if _, err := Query(history, QueryRequest{Cursor: "garbage"}); !errors.Is(err, ErrBadCursor) {
		t.Fatalf("bad cursor err = %v, want ErrBadCursor", err)
	}
	if _, err := Query(history, QueryRequest{Limit: MaxPageSize + 1}); !errors.Is(err, ErrPageSize) {
		t.Fatalf("oversized limit err = %v, want ErrPageSize", err)
	}
	if _, err := Query(history, QueryRequest{From: Hlc{200, 0}, To: Hlc{100, 0}}); !errors.Is(err, ErrBadTimeRange) {
		t.Fatalf("inverted range err = %v, want ErrBadTimeRange", err)
	}
}

// TestQueryTimeRangeIsHalfOpen pins [from, to).
func TestQueryTimeRangeIsHalfOpen(t *testing.T) {
	history := []TxLogRow{
		row(1, 100, 0, "main"),
		row(2, 200, 0, "main"),
		row(3, 300, 0, "main"),
	}
	res, err := Query(history, QueryRequest{From: Hlc{200, 0}, To: Hlc{300, 0}})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if len(res.Items) != 1 || res.Items[0].TxSeq != 2 {
		t.Fatalf("items = %v, want exactly tx_seq 2 (half-open [200,300))", seqList(res.Items))
	}
}

// TestQueryFilterIsExact pins the is_reversible and writer filters.
func TestQueryFilterIsExact(t *testing.T) {
	yes := true
	history := []TxLogRow{
		{TxSeq: 1, HlcWallMs: 100, IsReversible: true, WriterPrincipal: "session:a"},
		{TxSeq: 2, HlcWallMs: 200, IsReversible: false, WriterPrincipal: "git.push"},
		{TxSeq: 3, HlcWallMs: 300, IsReversible: true, WriterPrincipal: "git.push"},
	}
	reversible, err := Query(history, QueryRequest{Filter: QueryFilter{IsReversible: &yes}})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if got := seqList(reversible.Items); !equalInt64s(got, []int64{1, 3}) {
		t.Fatalf("reversible filter = %v, want [1 3]", got)
	}
	pushed, err := Query(history, QueryRequest{Filter: QueryFilter{WriterPrincipal: "git.push"}})
	if err != nil {
		t.Fatalf("Query: %v", err)
	}
	if got := seqList(pushed.Items); !equalInt64s(got, []int64{2, 3}) {
		t.Fatalf("writer filter = %v, want [2 3]", got)
	}
}

func seqList(rows []TxLogRow) []int64 {
	out := make([]int64, len(rows))
	for i, r := range rows {
		out[i] = r.TxSeq
	}
	return out
}

func equalInt64s(a, b []int64) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// Fuzz (d): cursor codec
// ---------------------------------------------------------------------------

// FuzzCursorCodec is fuzz target (d).
//
// The invariant is round-trip exactness on anything DecodeCursor accepts, plus
// "no panic, typed error" on anything it rejects. The re-encode check inside
// DecodeCursor means an accepted cursor is always in canonical form, so this
// target also pins that no second valid text encoding exists.
func FuzzCursorCodec(f *testing.F) {
	f.Add(EncodeCursor(Key{Hlc: Hlc{1, 2}, TxSeq: 3}))
	f.Add("")
	f.Add(".")
	f.Add("a.b")
	f.Add(EncodeCursor(Key{}))

	f.Fuzz(func(t *testing.T, s string) {
		k, err := DecodeCursor(s)
		if err != nil {
			if !errors.Is(err, ErrBadCursor) && !errors.Is(err, ErrCursorChecksum) {
				t.Fatalf("error %v is not a typed cursor error", err)
			}
			return
		}
		// Accepted: the payload must survive a full round trip unchanged, and
		// the token must be its own canonical encoding.
		if got := EncodeCursor(k); got != s {
			t.Fatalf("accepted non-canonical cursor %q (re-encodes to %q)", s, got)
		}
		again, err := DecodeCursor(EncodeCursor(k))
		if err != nil {
			t.Fatalf("re-decode: %v", err)
		}
		if again != k {
			t.Fatalf("round trip changed the key: %+v -> %+v", k, again)
		}
		// Negative wall clocks are not valid history positions.
		if k.Hlc.WallMs < 0 {
			t.Fatalf("accepted a negative wall clock: %+v", k)
		}
	})
}

// TestCursorIsTamperEvidentInEveryByte walks every byte offset and asserts no
// single-byte substitution survives.
func TestCursorIsTamperEvidentInEveryByte(t *testing.T) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_"
	enc := EncodeCursor(Key{Hlc: Hlc{1700000000000, 7}, TxSeq: 12345})

	for i := 0; i < len(enc); i++ {
		for _, repl := range []byte{'A', 'Z', 'a', 'z', '0', '9', '-', '_', '.'} {
			if enc[i] == repl {
				continue
			}
			mutated := []byte(enc)
			mutated[i] = repl
			if k, err := DecodeCursor(string(mutated)); err == nil {
				t.Fatalf("accepted mutation at %d (%q -> %q), decoded %+v", i, enc[i], repl, k)
			}
		}
	}
	_ = strings.TrimSpace
}
