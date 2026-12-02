package eh

import (
	"strings"
	"testing"
)

// TestHunksExactOutput pins the unified-hunk shape against hand-computed values.
func TestHunksExactOutput(t *testing.T) {
	tests := []struct {
		name string
		a, b []string
		want []Hunk
	}{
		{
			name: "identical",
			a:    splitLines([]byte("a\nb\n")),
			b:    splitLines([]byte("a\nb\n")),
			want: nil,
		},
		{
			name: "single line change in the middle",
			a:    splitLines([]byte("1\n2\n3\n")),
			b:    splitLines([]byte("1\nX\n3\n")),
			want: []Hunk{{
				OldStart: 1, OldLines: 3, NewStart: 1, NewLines: 3,
				Lines: []string{" 1", "-2", "+X", " 3"},
			}},
		},
		{
			name: "pure insertion at the end",
			a:    splitLines([]byte("a\n")),
			b:    splitLines([]byte("a\nb\n")),
			want: []Hunk{{
				OldStart: 1, OldLines: 1, NewStart: 1, NewLines: 2,
				Lines: []string{" a", "+b"},
			}},
		},
		{
			name: "pure deletion",
			a:    splitLines([]byte("a\nb\n")),
			b:    splitLines([]byte("a\n")),
			want: []Hunk{{
				OldStart: 1, OldLines: 2, NewStart: 1, NewLines: 1,
				Lines: []string{" a", "-b"},
			}},
		},
		{
			name: "file created from nothing",
			a:    nil,
			b:    splitLines([]byte("x\ny\n")),
			want: []Hunk{{
				// A zero-length old range is printed as the line BEFORE the
				// change: start 0.
				OldStart: 0, OldLines: 0, NewStart: 1, NewLines: 2,
				Lines: []string{"+x", "+y"},
			}},
		},
		{
			name: "file deleted entirely",
			a:    splitLines([]byte("x\n")),
			b:    nil,
			want: []Hunk{{
				OldStart: 1, OldLines: 1, NewStart: 0, NewLines: 0,
				Lines: []string{"-x"},
			}},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Hunks(tc.a, tc.b)
			if len(got) != len(tc.want) {
				t.Fatalf("hunk count = %d, want %d: %+v", len(got), len(tc.want), got)
			}
			for i := range tc.want {
				assertHunkEqual(t, i, got[i], tc.want[i])
			}
		})
	}
}

func assertHunkEqual(t *testing.T, i int, got, want Hunk) {
	t.Helper()
	if got.OldStart != want.OldStart || got.OldLines != want.OldLines ||
		got.NewStart != want.NewStart || got.NewLines != want.NewLines {
		t.Fatalf("hunk[%d] range = (-%d,%d) (+%d,%d), want (-%d,%d) (+%d,%d)",
			i, got.OldStart, got.OldLines, got.NewStart, got.NewLines,
			want.OldStart, want.OldLines, want.NewStart, want.NewLines)
	}
	if !equalStrings(got.Lines, want.Lines) {
		t.Fatalf("hunk[%d] lines = %q, want %q", i, got.Lines, want.Lines)
	}
}

// TestHunksSeparateHunksWhenFarApart pins that distant changes do not merge,
// which is the context-grouping rule.
func TestHunksSeparateHunksWhenFarApart(t *testing.T) {
	var a, b []string
	for i := 0; i < 40; i++ {
		a = append(a, "line"+itoa(i)+"\n")
		b = append(b, "line"+itoa(i)+"\n")
	}
	b[2] = "CHANGED-EARLY\n"
	b[35] = "CHANGED-LATE\n"

	hunks := Hunks(a, b)
	if len(hunks) != 2 {
		t.Fatalf("hunk count = %d, want 2: %+v", len(hunks), hunks)
	}
	if !containsLine(hunks[0].Lines, "-line2") || !containsLine(hunks[0].Lines, "+CHANGED-EARLY") {
		t.Fatalf("first hunk = %+v", hunks[0])
	}
	if !containsLine(hunks[1].Lines, "-line35") || !containsLine(hunks[1].Lines, "+CHANGED-LATE") {
		t.Fatalf("second hunk = %+v", hunks[1])
	}
	// The early hunk must start at line 1 (context clamped at the file start).
	if hunks[0].OldStart != 1 {
		t.Fatalf("first hunk old_start = %d, want 1", hunks[0].OldStart)
	}
}

// TestHunksMergeWhenClose pins the inverse: nearby changes share a hunk.
func TestHunksMergeWhenClose(t *testing.T) {
	a := splitLines([]byte("a\nb\nc\nd\ne\n"))
	b := splitLines([]byte("a\nB\nc\nD\ne\n"))
	hunks := Hunks(a, b)
	if len(hunks) != 1 {
		t.Fatalf("hunk count = %d, want 1: %+v", len(hunks), hunks)
	}
	want := []string{" a", "-b", "+B", " c", "-d", "+D", " e"}
	if !equalStrings(hunks[0].Lines, want) {
		t.Fatalf("lines = %q, want %q", hunks[0].Lines, want)
	}
}

// TestHunksLineAccountingIsConsistent asserts the invariant that every hunk's
// line counts equal the number of prefixed lines it contains — the property that
// makes the hunk header trustworthy.
func TestHunksLineAccountingIsConsistent(t *testing.T) {
	a := splitLines([]byte("one\ntwo\nthree\nfour\nfive\nsix\n"))
	b := splitLines([]byte("one\nTWO\nthree\nfour\nFIVE\nsix\nseven\n"))
	for i, h := range Hunks(a, b) {
		var oldCount, newCount int
		for _, line := range h.Lines {
			switch line[0] {
			case ' ':
				oldCount++
				newCount++
			case '-':
				oldCount++
			case '+':
				newCount++
			default:
				t.Fatalf("hunk[%d] line %q has an unknown prefix", i, line)
			}
		}
		if oldCount != h.OldLines || newCount != h.NewLines {
			t.Fatalf("hunk[%d] counts (-%d,%d) do not match its lines (%d,%d)",
				i, h.OldLines, h.NewLines, oldCount, newCount)
		}
	}
}

// TestMyersDiffIsMinimalAgainstBruteForceLCS is the differential reference for
// the edit script: the script length must equal
// (len(a) - lcs) + (len(b) - lcs), with the LCS computed here by the textbook
// quadratic DP that shares no code with the Myers implementation.
func TestMyersDiffIsMinimalAgainstBruteForceLCS(t *testing.T) {
	cases := [][2]string{
		{"a\nb\nc\na\nb\nb\na\n", "c\nb\na\nb\na\nc\n"},
		{"1\n2\n3\n", "1\nX\n3\n"},
		{"a\n", "a\nb\n"},
		{"a\nb\n", "a\n"},
		{"", "x\ny\n"},
		{"x\n", ""},
		{"a\nb\nc\nd\ne\n", "e\nd\nc\nb\na\n"},
		{"same\n", "same\n"},
	}
	for _, tc := range cases {
		a, b := splitLines([]byte(tc[0])), splitLines([]byte(tc[1]))

		ops := myersDiff(a, b)
		var edits int
		var replayA, replayB []string
		for _, op := range ops {
			switch op.Kind {
			case ' ':
				replayA = append(replayA, op.Text)
				replayB = append(replayB, op.Text)
			case '-':
				replayA = append(replayA, op.Text)
				edits++
			case '+':
				replayB = append(replayB, op.Text)
				edits++
			}
		}
		// The script must replay both sides exactly.
		if !equalStrings(replayA, a) {
			t.Fatalf("a=%q: replay of old side = %q", a, replayA)
		}
		if !equalStrings(replayB, b) {
			t.Fatalf("b=%q: replay of new side = %q", b, replayB)
		}
		// And it must be a shortest script.
		lcs := bruteForceLCS(a, b)
		want := (len(a) - lcs) + (len(b) - lcs)
		if edits != want {
			t.Fatalf("a=%q b=%q: edit count = %d, want the minimum %d (lcs=%d)",
				a, b, edits, want, lcs)
		}
	}
}

// bruteForceLCS is the O(n*m) textbook longest-common-subsequence length.
func bruteForceLCS(a, b []string) int {
	dp := make([][]int, len(a)+1)
	for i := range dp {
		dp[i] = make([]int, len(b)+1)
	}
	for i := 1; i <= len(a); i++ {
		for j := 1; j <= len(b); j++ {
			if a[i-1] == b[j-1] {
				dp[i][j] = dp[i-1][j-1] + 1
				continue
			}
			dp[i][j] = max(dp[i-1][j], dp[i][j-1])
		}
	}
	return dp[len(a)][len(b)]
}

func containsLine(lines []string, want string) bool {
	for _, l := range lines {
		if l == want {
			return true
		}
	}
	return false
}

// TestSplitLinesPreservesTrailingNewline pins the off-by-one that makes a diff
// report a spurious change when a file gains or loses its final newline.
func TestSplitLinesPreservesTrailingNewline(t *testing.T) {
	withNL := splitLines([]byte("a\nb\n"))
	withoutNL := splitLines([]byte("a\nb"))
	if equalStrings(withNL, withoutNL) {
		t.Fatal("a trailing newline did not produce a distinguishable line set")
	}
	if len(withNL) != 2 || len(withoutNL) != 2 {
		t.Fatalf("line counts = %d and %d, want 2 and 2", len(withNL), len(withoutNL))
	}
	if !strings.HasSuffix(withNL[1], "\n") || strings.HasSuffix(withoutNL[1], "\n") {
		t.Fatalf("newline markers lost: %q / %q", withNL, withoutNL)
	}
	if got := splitLines(nil); got != nil {
		t.Fatalf("splitLines(nil) = %q, want nil", got)
	}
}

// TestDiffReportsExactPathSetAndKinds pins the whole diff result.
func TestDiffReportsExactPathSetAndKinds(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	a := buildSnapshot(t, trees, blobs, map[string]string{
		"same.txt":     "unchanged\n",
		"mod.txt":      "old\n",
		"gone.txt":     "bye\n",
		"dir/keep.txt": "keep\n",
	})
	b := buildSnapshot(t, trees, blobs, map[string]string{
		"same.txt":     "unchanged\n",
		"mod.txt":      "new\n",
		"added.txt":    "hi\n",
		"dir/keep.txt": "keep\n",
	})

	res, err := Diff(trees, blobs, a, b, DiffOptions{})
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	want := []ChangedPath{
		{Path: "added.txt", Kind: ChangeAdded},
		{Path: "gone.txt", Kind: ChangeRemoved},
		{Path: "mod.txt", Kind: ChangeModified},
	}
	if len(res.ChangedPaths) != len(want) {
		t.Fatalf("changed path count = %d, want %d: %+v", len(res.ChangedPaths), len(want), res.ChangedPaths)
	}
	for i := range want {
		if res.ChangedPaths[i].Path != want[i].Path || res.ChangedPaths[i].Kind != want[i].Kind {
			t.Fatalf("changed[%d] = %+v, want %s/%s", i, res.ChangedPaths[i], want[i].Kind, want[i].Path)
		}
	}
	// The modified path must carry a hunk proving the content delta.
	mod := res.ChangedPaths[2]
	if len(mod.Hunks) != 1 {
		t.Fatalf("modified path hunks = %d, want 1", len(mod.Hunks))
	}
	if !equalStrings(mod.Hunks[0].Lines, []string{"-old", "+new"}) {
		t.Fatalf("modified hunk lines = %q", mod.Hunks[0].Lines)
	}
}

// TestDiffOmitsHunksAboveTheLazyThreshold pins api_contract.md's lazy rule.
func TestDiffOmitsHunksAboveTheLazyThreshold(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	oldFiles := make(map[string]string, HunkLazyThreshold+1)
	newFiles := make(map[string]string, HunkLazyThreshold+1)
	for i := 0; i <= HunkLazyThreshold; i++ {
		p := "f" + itoa(i) + ".txt"
		oldFiles[p] = "old\n"
		newFiles[p] = "new\n"
	}
	a := buildSnapshot(t, trees, blobs, oldFiles)
	b := buildSnapshot(t, trees, blobs, newFiles)

	res, err := Diff(trees, blobs, a, b, DiffOptions{})
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	if len(res.ChangedPaths) != HunkLazyThreshold+1 {
		t.Fatalf("changed count = %d, want %d", len(res.ChangedPaths), HunkLazyThreshold+1)
	}
	for i, cp := range res.ChangedPaths {
		if cp.Hunks != nil {
			t.Fatalf("changed[%d] carries hunks despite %d changed paths", i, len(res.ChangedPaths))
		}
	}

	// Explicitly asking for them must override the lazy default.
	res, err = Diff(trees, blobs, a, b, DiffOptions{IncludeHunks: true})
	if err != nil {
		t.Fatalf("Diff(IncludeHunks): %v", err)
	}
	for i, cp := range res.ChangedPaths {
		if len(cp.Hunks) == 0 {
			t.Fatalf("changed[%d] has no hunks despite IncludeHunks", i)
		}
	}
}

func TestDiffAtExactlyTheThresholdIncludesHunks(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	oldFiles := make(map[string]string, HunkLazyThreshold)
	newFiles := make(map[string]string, HunkLazyThreshold)
	for i := 0; i < HunkLazyThreshold; i++ {
		p := "f" + itoa(i) + ".txt"
		oldFiles[p] = "old\n"
		newFiles[p] = "new\n"
	}
	res, err := Diff(trees, blobs,
		buildSnapshot(t, trees, blobs, oldFiles),
		buildSnapshot(t, trees, blobs, newFiles), DiffOptions{})
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	if len(res.ChangedPaths) != HunkLazyThreshold {
		t.Fatalf("changed count = %d, want %d", len(res.ChangedPaths), HunkLazyThreshold)
	}
	for i, cp := range res.ChangedPaths {
		if len(cp.Hunks) == 0 {
			t.Fatalf("changed[%d] has no hunks at exactly the threshold", i)
		}
	}
}

// TestDiffEmptyBetweenIdenticalSnapshots pins the empty case: no changed paths,
// and an empty (non-nil) slice so the JSON shape is [] not null.
func TestDiffEmptyBetweenIdenticalSnapshots(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	files := map[string]string{"a": "1\n"}
	root := buildSnapshot(t, trees, blobs, files)
	res, err := Diff(trees, blobs, root, root, DiffOptions{})
	if err != nil {
		t.Fatalf("Diff: %v", err)
	}
	if len(res.ChangedPaths) != 0 {
		t.Fatalf("changed paths = %+v, want none", res.ChangedPaths)
	}
	if res.ChangedPaths == nil {
		t.Fatal("ChangedPaths must be an empty slice, not nil (JSON [] not null)")
	}
}
