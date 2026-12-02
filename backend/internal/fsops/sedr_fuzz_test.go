package fsops

import (
	"bytes"
	"context"
	"io"
	"testing"
)

// FuzzSedRWindow asserts the fs_sed_r window contract for arbitrary (content, start, end)
// triples. The laws are the ones the hardening directive names, made executable:
//
//  1. never panics;
//  2. never returns more than SedRMaxLines lines;
//  3. every returned line index is inside [1, total_lines];
//  4. window boundaries are exact: the returned lines are exactly the input's lines
//     [max(start,1) .. min(end,total)], in order, with no duplication or omission;
//  5. total_lines depends only on content, never on the requested window.
//
// Law 4 is checked against an independently computed expectation (a naive split), which is
// the differential-reference technique: an optimised scanner and a naive one must agree, so a
// mutant in the scanner's buffer handling cannot pass.
func FuzzSedRWindow(f *testing.F) {
	seeds := []struct {
		content    string
		start, end int
	}{
		{"alpha\nbeta\ngamma\n", 1, 3},
		{"alpha\nbeta\ngamma", 1, 3},
		{"a\n", 1, 1},
		{"a", 1, 1},
		{"", 1, 1},
		{"\n\n\n", 2, 3},
		{"a\r\nb\r\n", 1, 2},
		{"x", 5, 9},
		{"x\ny", 2, 99},
		{"one", 1, 2000},
		{"a\nb\nc\nd\n", 2, 3},
	}
	for _, s := range seeds {
		f.Add(s.content, s.start, s.end)
	}

	f.Fuzz(func(t *testing.T, content string, start, end int) {
		// Clamp to a representable window before calling: the fuzzer can produce
		// arbitrary ints, and validateWindow is what refuses those. Only the accepted
		// domain is under test here.
		if start <= 0 || end <= 0 || end < start || end-start+1 > SedRMaxLines {
			if _, _, err := scanLines((&stringReader{s: content}), start, end, SedRMaxLines); err == nil &&
				start > 0 && end >= start && end-start+1 <= SedRMaxLines {
				t.Fatal("an accepted window returned an error")
			}
			return
		}
		lines, total, err := scanLines((&stringReader{s: content}), start, end, SedRMaxLines)
		if err != nil {
			t.Fatalf("scan of len=%d window [%d,%d] failed: %v", len(content), start, end, err)
		}

		// Law 5: total depends only on content.
		want := naiveLines(content)
		if total != len(want) {
			t.Fatalf("total_lines = %d for %q, want %d", total, content, len(want))
		}
		// Law 2.
		if len(lines) > SedRMaxLines {
			t.Fatalf("returned %d lines, cap is %d", len(lines), SedRMaxLines)
		}
		// Law 4: exact boundaries, verified against the naive splitter.
		lo := start
		if lo < 1 {
			lo = 1
		}
		hi := end
		if hi > len(want) {
			hi = len(want)
		}
		var expect []string
		if lo <= hi {
			expect = want[lo-1 : hi]
		}
		if len(lines) != len(expect) {
			t.Fatalf("window [%d,%d] of %q returned %d lines, want %d (%q vs %q)",
				start, end, content, len(lines), len(expect), lines, expect)
		}
		for i := range expect {
			if lines[i] != expect[i] {
				t.Fatalf("window line %d = %q, want %q", i, lines[i], expect[i])
			}
		}
		// Law 3: every returned index lies inside the file.
		if len(lines) > 0 && (lo > total || hi > total) {
			t.Fatalf("returned lines for a window outside the file: [%d,%d] total=%d", lo, hi, total)
		}
	})
}

// naiveLines is the differential reference: split on '\n', drop the empty element a trailing
// newline produces, and keep an unterminated tail. It is deliberately the obvious
// implementation, so a scanner optimised for chunked reads is checked against something that
// cannot share its bugs.
func naiveLines(s string) []string {
	if s == "" {
		return nil
	}
	var out []string
	cur := make([]byte, 0, 64)
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			out = append(out, string(cur))
			cur = cur[:0]
			continue
		}
		cur = append(cur, s[i])
	}
	if len(cur) > 0 {
		out = append(out, string(cur))
	}
	return out
}

// stringReader is an io.Reader over a string that deliberately returns short reads, so the
// scanner's chunk-boundary handling is exercised by every input rather than only huge ones.
type stringReader struct {
	s   string
	off int
}

// Read implements io.Reader, returning at most chunking bytes per call.
func (r *stringReader) Read(p []byte) (int, error) {
	if r.off >= len(r.s) {
		return 0, io.EOF
	}
	n := copy(p, r.s[r.off:])
	// A short read (n < len(p)) with a nil error is legal and is exactly the case a scanner
	// most often gets wrong, so it is produced on purpose.
	if n > stringReaderChunk {
		n = stringReaderChunk
	}
	r.off += n
	return n, nil
}

// stringReaderChunk bounds how much one Read returns, forcing multiple reads for long strings.
const stringReaderChunk = 7

// TestScanLinesBoundaryCases is the readable companion to FuzzSedRWindow: the exact rows a
// reader wants to see, with the differential reference applied explicitly.
func TestScanLinesBoundaryCases(t *testing.T) {
	cases := []struct {
		in         string
		start, end int
		want       []string
		wantTotal  int
	}{
		{"a\nb\nc\n", 1, 3, []string{"a", "b", "c"}, 3},
		{"a\nb\nc", 1, 3, []string{"a", "b", "c"}, 3},
		{"a\nb\nc\n", 2, 2, []string{"b"}, 3},
		{"a\nb\nc\n", 3, 3, []string{"c"}, 3},
		{"a\nb\nc\n", 4, 5, nil, 3},
		{"a", 1, 1, []string{"a"}, 1},
		{"", 1, 1, nil, 0},
		{"\n", 1, 1, []string{""}, 1},
		{"\n\n", 1, 2, []string{"", ""}, 2},
	}
	for _, tc := range cases {
		lines, total, err := scanLines((&stringReader{s: tc.in}), tc.start, tc.end, SedRMaxLines)
		if err != nil {
			t.Fatalf("scan(%q): %v", tc.in, err)
		}
		if total != tc.wantTotal {
			t.Fatalf("scan(%q) total = %d, want %d", tc.in, total, tc.wantTotal)
		}
		if len(lines) != len(tc.want) {
			t.Fatalf("scan(%q) = %q, want %q", tc.in, lines, tc.want)
		}
		for i := range tc.want {
			if lines[i] != tc.want[i] {
				t.Fatalf("scan(%q)[%d] = %q, want %q", tc.in, i, lines[i], tc.want[i])
			}
		}
	}
}

// TestScanLinesRefusesOverlongLine proves the single-line memory bound is enforced with the
// documented code rather than an allocation failure.
func TestScanLinesRefusesOverlongLine(t *testing.T) {
	big := make([]byte, SedRMaxLineBytes+1024)
	for i := range big {
		big[i] = 'x'
	}
	// bytes.NewReader: the bound is checked on partial data; 7-byte stringReader would
	// need ~1M reads to feed SedRMaxLineBytes+1 before ErrLineTooLong (chunk stress is
	// elsewhere).
	_, _, err := scanLines(bytes.NewReader(big), 1, 1, SedRMaxLines)
	if !IsCode(err, CodeLineTooLong) {
		t.Fatalf("got %v, want ErrLineTooLong", err)
	}
}

// TestSedRWindowNoPanicOnHostileArgs runs the operator's validation over the numeric extremes a
// JSON number can carry. The law is totality plus a well-formed answer, not "always refuses": a
// positive in-range window like [1<<31, 1<<31] is a legitimate empty window past EOF, and
// treating it as an error would be a bug in the other direction.
func TestSedRWindowNoPanicOnHostileArgs(t *testing.T) {
	ops, gate, _, _, base := newTestOps(t)
	writeFile(t, base, "f.txt", "x\n")
	extreme := []int{0, -1, 1 << 31, -(1 << 31), 1<<31 - 1, -(1 << 31) + 1}
	for _, s := range extreme {
		for _, e := range extreme {
			res, err := ops.SedR(context.Background(),
				SedRArgs{Path: "f.txt", StartLine: s, EndLine: e})
			legal := s > 0 && e > 0 && e >= s && e-s+1 <= SedRMaxLines
			if !legal {
				if err == nil {
					t.Fatalf("window [%d,%d] should be refused", s, e)
				}
				if !IsCode(err, CodeInvalidArg) && !IsCode(err, CodeWindowTooLarge) {
					t.Fatalf("window [%d,%d]: unexpected code %v", s, e, err)
				}
				continue
			}
			if err != nil {
				t.Fatalf("legal window [%d,%d] refused: %v", s, e, err)
			}
			// A window past EOF is empty but total_lines is still reported.
			if res.TotalLines != 1 {
				t.Fatalf("window [%d,%d]: total_lines = %d, want 1", s, e, res.TotalLines)
			}
			if s > 1 && len(res.Lines) != 0 {
				t.Fatalf("window [%d,%d]: expected no lines, got %q", s, e, res.Lines)
			}
		}
	}
	// The refused cases must not have authorised a read; only the legal ones may.
	if gate.taintCommits() == 0 {
		t.Fatal("no legal window ever authorised a read")
	}
}
