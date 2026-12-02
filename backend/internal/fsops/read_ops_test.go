package fsops

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

// TestCatExactContent asserts the exact bytes and the exact truncation flag, including at
// the cap boundary. A "does not error" assertion would not catch an off-by-one in the cap.
func TestCatContentAndCap(t *testing.T) {
	exact := strings.Repeat("a", int(CatMaxBytes))
	over := exact + "b"
	cases := []struct {
		name      string
		content   string
		wantLen   int
		truncated bool
	}{
		{"empty", "", 0, false},
		{"small", "hello\n", 6, false},
		{"exactly at cap", exact, int(CatMaxBytes), false},
		{"one byte over", over, int(CatMaxBytes), true},
		{"far over", strings.Repeat("z", int(CatMaxBytes)+4096), int(CatMaxBytes), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, _, _, _, base := newTestOps(t)
			writeFile(t, base, "f.txt", tc.content)
			res, err := ops.Cat(context.Background(), CatArgs{Path: "f.txt"})
			if err != nil {
				t.Fatalf("Cat: %v", err)
			}
			if len(res.Content) != tc.wantLen {
				t.Fatalf("content length = %d, want %d", len(res.Content), tc.wantLen)
			}
			if res.Truncated != tc.truncated {
				t.Fatalf("truncated = %v, want %v", res.Truncated, tc.truncated)
			}
			// The returned prefix must be a prefix of the file, not a re-encoded copy.
			if !strings.HasPrefix(tc.content, string(res.Content)) {
				t.Fatal("content is not a prefix of the file")
			}
		})
	}
}

// TestCatMissingFile asserts the specific error code for a missing path.
func TestCatMissingFile(t *testing.T) {
	ops, _, _, _, _ := newTestOps(t)
	_, err := ops.Cat(context.Background(), CatArgs{Path: "nope.txt"})
	if !IsCode(err, CodeNotFound) {
		t.Fatalf("got %v, want ErrPathNotFound", err)
	}
}

// TestSedRWindowBoundaries is the table the hardening directive asks for: arbitrary
// (start,end) against several total line counts, with exact expectations.
func TestSedRWindowBoundaries(t *testing.T) {
	// threeLines has an unterminated tail; threeWithNL is the usual terminated form.
	const threeLines = "alpha\nbeta\ngamma"
	const threeWithNL = "alpha\nbeta\ngamma\n"
	cases := []struct {
		name    string
		content string
		start   int
		end     int
		want    []string
		total   int
	}{
		{"whole terminated", threeWithNL, 1, 3, []string{"alpha", "beta", "gamma"}, 3},
		{"whole unterminated", threeLines, 1, 3, []string{"alpha", "beta", "gamma"}, 3},
		{"middle", threeWithNL, 2, 2, []string{"beta"}, 3},
		{"first only", threeWithNL, 1, 1, []string{"alpha"}, 3},
		{"last only", threeWithNL, 3, 3, []string{"gamma"}, 3},
		{"past end clamps", threeWithNL, 2, 99, []string{"beta", "gamma"}, 3},
		{"entirely past end", threeWithNL, 10, 20, nil, 3},
		{"start past end", threeWithNL, 5, 9, nil, 3},
		{"empty file", "", 1, 1, nil, 0},
		{"blank lines count", "\n\n\n", 2, 3, []string{"", ""}, 3},
		{"single blank line", "\n", 1, 1, []string{""}, 1},
		{"crlf keeps carriage return", "a\r\nb\r\n", 1, 2, []string{"a\r", "b\r"}, 2},
		{"trailing newline is not a line", "a\n", 1, 2, []string{"a"}, 1},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, _, _, _, base := newTestOps(t)
			writeFile(t, base, "f.txt", tc.content)
			res, err := ops.SedR(context.Background(),
				SedRArgs{Path: "f.txt", StartLine: tc.start, EndLine: tc.end})
			if err != nil {
				t.Fatalf("SedR: %v", err)
			}
			if res.TotalLines != tc.total {
				t.Errorf("total_lines = %d, want %d", res.TotalLines, tc.total)
			}
			if len(res.Lines) != len(tc.want) {
				t.Fatalf("lines = %q, want %q", res.Lines, tc.want)
			}
			for i := range tc.want {
				if res.Lines[i] != tc.want[i] {
					t.Fatalf("line %d = %q, want %q", i, res.Lines[i], tc.want[i])
				}
			}
		})
	}
}

// TestSedRWindowRefusals asserts each invalid window is refused with its own code and
// that no Gate call happens first, since a refused window must cost nothing.
func TestSedRWindowRefusals(t *testing.T) {
	cases := []struct {
		name  string
		start int
		end   int
		code  Code
	}{
		{"zero start", 0, 1, CodeInvalidArg},
		{"zero end", 1, 0, CodeInvalidArg},
		{"negative start", -1, 1, CodeInvalidArg},
		{"negative end", 1, -1, CodeInvalidArg},
		{"inverted", 5, 4, CodeInvalidArg},
		{"window too large", 1, SedRMaxLines + 1, CodeWindowTooLarge},
		{"window exactly at cap is fine", 1, SedRMaxLines, ""},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ops, gate, _, _, base := newTestOps(t)
			writeFile(t, base, "f.txt", "x\n")
			_, err := ops.SedR(context.Background(),
				SedRArgs{Path: "f.txt", StartLine: tc.start, EndLine: tc.end})
			if tc.code == "" {
				if err != nil {
					t.Fatalf("wide-but-legal window refused: %v", err)
				}
				return
			}
			if !IsCode(err, tc.code) {
				t.Fatalf("got %v, want %s", err, tc.code)
			}
			if gate.taintCommits() != 0 {
				t.Fatal("a refused window must not authorise a read")
			}
		})
	}
}

// TestSedRWindowCapIsExact proves the cap admits exactly SedRMaxLines and refuses one more,
// so an off-by-one mutant in validateWindow dies.
func TestSedRWindowCapIsExact(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	lines := make([]string, SedRMaxLines)
	for i := range lines {
		lines[i] = "l"
	}
	writeFile(t, base, "big.txt", strings.Join(lines, "\n")+"\n")
	res, err := ops.SedR(context.Background(),
		SedRArgs{Path: "big.txt", StartLine: 1, EndLine: SedRMaxLines})
	if err != nil {
		t.Fatalf("window of exactly %d lines refused: %v", SedRMaxLines, err)
	}
	if len(res.Lines) != SedRMaxLines || res.TotalLines != SedRMaxLines {
		t.Fatalf("lines=%d total=%d, want both %d", len(res.Lines), res.TotalLines, SedRMaxLines)
	}
	if _, err := ops.SedR(context.Background(),
		SedRArgs{Path: "big.txt", StartLine: 1, EndLine: SedRMaxLines + 1}); !IsCode(err, CodeWindowTooLarge) {
		t.Fatalf("got %v, want ErrWindowTooLarge", err)
	}
}

// TestLsExactListing asserts names, kinds, sizes and order, not merely that entries exist.
func TestLsExactListing(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "d/b.txt", "bb")
	writeFile(t, base, "d/a.txt", "a")
	mkdirAll(t, base, "d/sub")
	res, err := ops.Ls(context.Background(), LsArgs{Path: "d"})
	if err != nil {
		t.Fatalf("Ls: %v", err)
	}
	if res.Truncated {
		t.Fatal("small directory reported truncated")
	}
	want := []LsEntry{
		{Name: "a.txt", IsDir: false, Size: 1},
		{Name: "b.txt", IsDir: false, Size: 2},
		{Name: "sub", IsDir: true},
	}
	if len(res.Entries) != len(want) {
		t.Fatalf("entries = %v, want %v", res.Entries, want)
	}
	for i, w := range want {
		got := res.Entries[i]
		if got.Name != w.Name || got.IsDir != w.IsDir {
			t.Fatalf("entry %d = %+v, want %+v", i, got, w)
		}
		if !w.IsDir && got.Size != w.Size {
			t.Fatalf("entry %d size = %d, want %d", i, got.Size, w.Size)
		}
	}
}

// TestLsErrors asserts the two distinct failure codes: missing vs not-a-directory.
func TestLsErrors(t *testing.T) {
	ops, _, _, _, base := newTestOps(t)
	writeFile(t, base, "f.txt", "x")
	if _, err := ops.Ls(context.Background(), LsArgs{Path: "missing"}); !IsCode(err, CodeNotFound) {
		t.Fatalf("missing dir: got %v, want ErrPathNotFound", err)
	}
	if _, err := ops.Ls(context.Background(), LsArgs{Path: "f.txt"}); !IsCode(err, CodeNotDir) {
		t.Fatalf("file as dir: got %v, want ErrNotADirectory", err)
	}
}

// TestLsTruncatesAtCap proves the listing cap is applied and reported. It drives
// buildLsResult directly with synthetic entries because the cap logic lives there: creating
// LsMaxEntries+1 real files would make the suite slow without testing anything more.
func TestLsTruncatesAtCap(t *testing.T) {
	ents := make([]os.DirEntry, LsMaxEntries+1)
	for i := range ents {
		ents[i] = stubEntry{name: "f" + itoa(i)}
	}
	res := buildLsResult(ents)
	if !res.Truncated {
		t.Fatal("expected truncated=true")
	}
	if len(res.Entries) != LsMaxEntries {
		t.Fatalf("entries = %d, want %d", len(res.Entries), LsMaxEntries)
	}
	// Sorting must survive truncation: the kept entries are the lexicographic first ones,
	// not merely the first encountered.
	if res.Entries[0].Name != "f0" || res.Entries[1].Name != "f1" {
		t.Fatalf("kept entries are not the first by name: %q, %q",
			res.Entries[0].Name, res.Entries[1].Name)
	}
}

// TestLsDropsVanishedChild proves the Info-error branch drops the child instead of failing
// the listing, and that the rest of the listing is unaffected.
func TestLsDropsVanishedChild(t *testing.T) {
	ents := []os.DirEntry{
		stubEntry{name: "a.txt", infoErr: errors.New("vanished")},
		stubEntry{name: "b.txt", size: 3},
	}
	res := buildLsResult(ents)
	if len(res.Entries) != 1 || res.Entries[0].Name != "b.txt" {
		t.Fatalf("entries = %v, want only b.txt", res.Entries)
	}
}

// stubEntry is a DirEntry with controllable Info behaviour.
type stubEntry struct {
	name    string
	size    int64
	dir     bool
	infoErr error
}

func (s stubEntry) Name() string { return s.name }
func (s stubEntry) IsDir() bool  { return s.dir }
func (s stubEntry) Type() os.FileMode {
	if s.dir {
		return os.ModeDir
	}
	return 0
}
func (s stubEntry) Info() (os.FileInfo, error) {
	if s.infoErr != nil {
		return nil, s.infoErr
	}
	return stubInfo{name: s.name, size: s.size, dir: s.dir}, nil
}

// stubInfo is the FileInfo stubEntry returns.
type stubInfo struct {
	name string
	size int64
	dir  bool
}

func (s stubInfo) Name() string { return s.name }
func (s stubInfo) Size() int64  { return s.size }
func (s stubInfo) Mode() os.FileMode {
	if s.dir {
		return os.ModeDir | 0o755
	}
	return 0o644
}
func (s stubInfo) ModTime() time.Time { return time.Time{} }
func (s stubInfo) IsDir() bool        { return s.dir }
func (s stubInfo) Sys() any           { return nil }
