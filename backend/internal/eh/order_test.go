package eh

import (
	"errors"
	"math/rand"
	"sort"
	"testing"
)

// row builds a history row fixture.
func row(txSeq int64, wallMs int64, counter uint32, branch string) TxLogRow {
	return TxLogRow{
		TxSeq:            txSeq,
		BranchID:         branch,
		HlcWallMs:        wallMs,
		HlcCounter:       counter,
		IsReversible:     true,
		ChangedPathCount: 1,
	}
}

func TestHlcCompareIsLexicographic(t *testing.T) {
	tests := []struct {
		a, b Hlc
		want int
	}{
		{Hlc{1, 0}, Hlc{1, 0}, 0},
		{Hlc{1, 0}, Hlc{2, 0}, -1},
		{Hlc{2, 0}, Hlc{1, 0}, 1},
		{Hlc{1, 0}, Hlc{1, 1}, -1},
		{Hlc{1, 1}, Hlc{1, 0}, 1},
		{Hlc{0, 0}, Hlc{0, 1}, -1},
		// A high counter never outranks a later millisecond, which is what
		// makes the pair a clock rather than a 64-bit packing.
		{Hlc{1, 4294967295}, Hlc{2, 0}, -1},
	}
	for _, tc := range tests {
		if got := tc.a.Compare(tc.b); got != tc.want {
			t.Errorf("%v.Compare(%v) = %d, want %d", tc.a, tc.b, got, tc.want)
		}
		if got := tc.b.Compare(tc.a); got != -tc.want {
			t.Errorf("compare is not antisymmetric for %v/%v", tc.a, tc.b)
		}
	}
}

// TestKeyOrdersByTriple pins that tx_seq breaks HLC ties. This is the property
// api_contract.md §1 depends on: without it two rows sharing an HLC would have
// no defined order and keyset pagination could skip one.
func TestKeyOrdersByTriple(t *testing.T) {
	base := Key{Hlc: Hlc{100, 5}, TxSeq: 10}
	tests := []struct {
		name string
		k    Key
		want int
	}{
		{"identical", Key{Hlc: Hlc{100, 5}, TxSeq: 10}, 0},
		{"lower tx_seq", Key{Hlc: Hlc{100, 5}, TxSeq: 9}, -1},
		{"higher tx_seq", Key{Hlc: Hlc{100, 5}, TxSeq: 11}, 1},
		{"lower counter wins over higher tx_seq", Key{Hlc: Hlc{100, 4}, TxSeq: 999}, -1},
		{"higher wall wins over lower tx_seq", Key{Hlc: Hlc{101, 0}, TxSeq: 0}, 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.k.Compare(base); got != tc.want {
				t.Fatalf("Compare = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestSortRowsProducesTotalOrder(t *testing.T) {
	// Deliberately includes two rows sharing an HLC but not a tx_seq, which a
	// two-element key would leave unordered.
	rows := []TxLogRow{
		row(30, 100, 0, "b"),
		row(10, 100, 0, "a"),
		row(20, 100, 0, "a"),
		row(40, 99, 9, "a"),
	}
	got := SortRows(rows)
	wantSeq := []int64{40, 10, 20, 30}
	for i, want := range wantSeq {
		if got[i].TxSeq != want {
			t.Fatalf("sorted[%d].TxSeq = %d, want %d (order %v)", i, got[i].TxSeq, want, seqs(got))
		}
	}
	// Must not mutate the caller's slice: immutability at package boundaries.
	if rows[0].TxSeq != 30 {
		t.Fatalf("SortRows mutated its input: %v", seqs(rows))
	}
	// Sorting twice is the identity.
	again := SortRows(got)
	if !equalSeq(again, got) {
		t.Fatalf("SortRows is not idempotent")
	}
}

func seqs(rows []TxLogRow) []int64 {
	out := make([]int64, len(rows))
	for i, r := range rows {
		out[i] = r.TxSeq
	}
	return out
}

func equalSeq(a, b []TxLogRow) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i].TxSeq != b[i].TxSeq {
			return false
		}
	}
	return true
}

// ---------------------------------------------------------------------------
// Cursor codec round trip
// ---------------------------------------------------------------------------

func TestCursorRoundTrip(t *testing.T) {
	keys := []Key{
		{Hlc: Hlc{0, 0}, TxSeq: 0},
		{Hlc: Hlc{1, 0}, TxSeq: 1},
		{Hlc: Hlc{1700000000000, 3}, TxSeq: 42},
		{Hlc: Hlc{1<<62 + 12345, 4294967295}, TxSeq: 1<<40 + 7},
	}
	for _, k := range keys {
		enc := EncodeCursor(k)
		got, err := DecodeCursor(enc)
		if err != nil {
			t.Fatalf("DecodeCursor(%q): %v", enc, err)
		}
		if got != k {
			t.Fatalf("round trip = %+v, want %+v", got, k)
		}
		// Encoding is deterministic: an equal key yields an identical token,
		// so cursors are comparable and cache-friendly.
		if again := EncodeCursor(got); again != enc {
			t.Fatalf("re-encode = %q, want %q", again, enc)
		}
	}
}

func TestDecodeCursorRejectsTruncatedInput(t *testing.T) {
	enc := EncodeCursor(Key{Hlc: Hlc{1700000000000, 3}, TxSeq: 42})
	for cut := 1; cut < len(enc); cut++ {
		truncated := enc[:cut]
		if _, err := DecodeCursor(truncated); err == nil {
			t.Fatalf("accepted cursor truncated to %d of %d bytes: %q", cut, len(enc), truncated)
		}
	}
	if _, err := DecodeCursor(""); err == nil {
		t.Fatal("accepted an empty cursor")
	}
}

func TestDecodeCursorRejectsBitFlips(t *testing.T) {
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_."
	enc := EncodeCursor(Key{Hlc: Hlc{1700000000000, 3}, TxSeq: 42})

	var accepted int
	for i := 0; i < len(enc); i++ {
		for _, replacement := range []byte{'A', 'z', '0', '-', '_'} {
			if enc[i] == replacement {
				continue
			}
			mutated := []byte(enc)
			mutated[i] = replacement
			if !isAlphabetByte(mutated, alphabet) {
				continue
			}
			if _, err := DecodeCursor(string(mutated)); err == nil {
				accepted++
				t.Fatalf("accepted a bit-flipped cursor at %d: %q", i, mutated)
			}
		}
	}
	if accepted != 0 {
		t.Fatalf("%d mutated cursors were accepted", accepted)
	}
}

func isAlphabetByte(b []byte, alphabet string) bool {
	for _, c := range []byte(alphabet) {
		found := false
		for _, x := range b {
			if x == c {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

func TestDecodeCursorTypedErrors(t *testing.T) {
	enc := EncodeCursor(Key{Hlc: Hlc{5, 1}, TxSeq: 2})
	parts := splitOnce(enc, cursorSeparator)

	tests := []struct {
		name string
		in   string
		want error
	}{
		{"no separator", "abc", ErrBadCursor},
		{"two separators", enc + ".x", ErrBadCursor},
		{"bad base64 payload", "!!!!." + parts[1], ErrBadCursor},
		{"bad base64 checksum", parts[0] + ".!!!!", ErrBadCursor},
		{"short checksum", parts[0] + ".AAAA", ErrBadCursor},
		{"checksum mismatch", parts[0] + "." + flipFirst(parts[1]), ErrCursorChecksum},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			_, err := DecodeCursor(tc.in)
			if err == nil {
				t.Fatalf("accepted %q", tc.in)
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("err = %v, want %v", err, tc.want)
			}
		})
	}
}

func splitOnce(s, sep string) []string {
	for i := 0; i+len(sep) <= len(s); i++ {
		if s[i:i+len(sep)] == sep {
			return []string{s[:i], s[i+len(sep):]}
		}
	}
	return []string{s}
}

func flipFirst(s string) string {
	if s == "" {
		return "A"
	}
	if s[0] == 'A' {
		return "B" + s[1:]
	}
	return "A" + s[1:]
}

func TestNormalizePageSize(t *testing.T) {
	tests := []struct {
		limit int
		want  int
		bad   bool
	}{
		{0, DefaultPageSize, false},
		{1, 1, false},
		{MaxPageSize, MaxPageSize, false},
		{MaxPageSize + 1, 0, true},
		{-1, 0, true},
	}
	for _, tc := range tests {
		got, err := NormalizePageSize(tc.limit)
		if tc.bad {
			if err == nil {
				t.Errorf("NormalizePageSize(%d) = %d, want error", tc.limit, got)
			}
			if !errors.Is(err, ErrPageSize) {
				t.Errorf("err = %v, want ErrPageSize", err)
			}
			continue
		}
		if err != nil {
			t.Errorf("NormalizePageSize(%d): %v", tc.limit, err)
		}
		if got != tc.want {
			t.Errorf("NormalizePageSize(%d) = %d, want %d", tc.limit, got, tc.want)
		}
	}
}

// ---------------------------------------------------------------------------
// Seed for the pagination fuzz loop (the exhaustive version lives in fuzz_test)
// ---------------------------------------------------------------------------

func TestPaginationSeededNoSkipNoDup(t *testing.T) {
	const (
		rows   = 500
		pageSz = 7
	)
	for seed := int64(1); seed <= 20; seed++ {
		rng := rand.New(rand.NewSource(seed))
		input := generateHistory(rng, rows)

		var collected []TxLogRow
		var cursor string
		pages := 0
		for {
			res, err := Query(input, QueryRequest{Limit: pageSz, Cursor: cursor})
			if err != nil {
				t.Fatalf("seed %d page %d: %v", seed, pages, err)
			}
			collected = append(collected, res.Items...)
			if !res.HasMore {
				if res.NextCursor != "" {
					t.Fatalf("seed %d: has_more=false but next_cursor=%q", seed, res.NextCursor)
				}
				break
			}
			cursor = res.NextCursor
			pages++
			if pages > rows+2 {
				t.Fatalf("seed %d: pagination did not terminate", seed)
			}
		}

		want := SortRows(input)
		if len(collected) != len(want) {
			t.Fatalf("seed %d: collected %d rows, want %d", seed, len(collected), len(want))
		}
		seen := make(map[int64]struct{}, len(collected))
		for i, r := range collected {
			if r.TxSeq != want[i].TxSeq {
				t.Fatalf("seed %d: position %d = tx_seq %d, want %d", seed, i, r.TxSeq, want[i].TxSeq)
			}
			if _, dup := seen[r.TxSeq]; dup {
				t.Fatalf("seed %d: duplicate tx_seq %d", seed, r.TxSeq)
			}
			seen[r.TxSeq] = struct{}{}
		}
	}
}

// generateHistory builds a history with intentional HLC collisions and
// multiple branches.
func generateHistory(rng *rand.Rand, n int) []TxLogRow {
	branches := []string{"main", "fork-a", "fork-b", "scratch"}
	out := make([]TxLogRow, 0, n)
	var wall int64 = 1_700_000_000_000
	for i := 0; i < n; i++ {
		// Deliberate duplicates: many rows share a (wall, counter) pair, so
		// only the tx_seq tiebreak keeps the order total.
		if rng.Intn(4) == 0 {
			wall += int64(rng.Intn(3))
		}
		out = append(out, TxLogRow{
			TxSeq:           int64(i + 1),
			BranchID:        branches[rng.Intn(len(branches))],
			HlcWallMs:       wall,
			HlcCounter:      uint32(rng.Intn(3)),
			IsReversible:    rng.Intn(5) != 0,
			WriterPrincipal: []string{"session:a", "session:b", "host_external"}[rng.Intn(3)],
		})
	}
	// Shuffle so the input order is not already the output order.
	rng.Shuffle(len(out), func(i, j int) { out[i], out[j] = out[j], out[i] })
	return out
}

// sortedStrings is a test helper for set assertions.
func sortedStrings(in []string) []string {
	out := append([]string(nil), in...)
	sort.Strings(out)
	return out
}

// equalStrings reports exact element-wise equality, including order.
func equalStrings(a, b []string) bool {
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
