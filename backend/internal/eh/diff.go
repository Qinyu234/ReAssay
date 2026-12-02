package eh

import (
	"fmt"
	"sort"
	"strings"
)

// Diff shape constants.
const (
	// HunkLazyThreshold is api_contract.md §1.2's rule: hunks are omitted
	// unless there are at most this many changed paths. Above it the UI shows
	// the path list and fetches per-file hunks on demand.
	HunkLazyThreshold = 50
	// lineContext is the number of unchanged lines kept around each change in a
	// unified hunk, matching `git diff -U3`.
	lineContext = 3
)

// Change kinds reported by eh.diff.
const (
	ChangeAdded    = "added"
	ChangeRemoved  = "removed"
	ChangeModified = "modified"
)

// Hunk is api_contract.md §1.2's git-shaped unified hunk.
type Hunk struct {
	OldStart int      `json:"old_start"`
	OldLines int      `json:"old_lines"`
	NewStart int      `json:"new_start"`
	NewLines int      `json:"new_lines"`
	Lines    []string `json:"lines"`
}

// ChangedPath is one entry of eh.diff's changed_paths.
type ChangedPath struct {
	Path  string `json:"path"`
	Kind  string `json:"kind"`
	Hunks []Hunk `json:"hunks,omitempty"`
}

// DiffResult is eh.diff's response.
type DiffResult struct {
	ChangedPaths []ChangedPath `json:"changed_paths"`
}

// DiffOptions tunes the diff computation.
type DiffOptions struct {
	// IncludeHunks forces hunks on even above HunkLazyThreshold. The contract
	// default omits them; a caller that already knows the path count is small
	// can ask for them explicitly (eh.reconstruct uses this for one file).
	IncludeHunks bool
}

// Diff computes the changed paths between two snapshots.
//
// Ordering is deterministic: paths sort lexicographically, so a UI diff and a
// test expectation never disagree about sequence. Hunk presence follows
// api_contract.md: omitted unless the changed-path count is at most
// HunkLazyThreshold (or IncludeHunks is set).
func Diff(trees TreeLoader, blobs BlobReader, a, b Hash, opts DiffOptions) (DiffResult, error) {
	oldFiles, err := FlattenTree(trees, a)
	if err != nil {
		return DiffResult{}, fmt.Errorf("eh: diff base: %w", err)
	}
	newFiles, err := FlattenTree(trees, b)
	if err != nil {
		return DiffResult{}, fmt.Errorf("eh: diff target: %w", err)
	}

	paths := unionPaths(oldFiles, newFiles)
	changed := make([]ChangedPath, 0, len(paths))
	for _, p := range paths {
		oldH, inOld := oldFiles[p]
		newH, inNew := newFiles[p]
		switch {
		case !inOld:
			changed = append(changed, ChangedPath{Path: p, Kind: ChangeAdded})
		case !inNew:
			changed = append(changed, ChangedPath{Path: p, Kind: ChangeRemoved})
		case oldH != newH:
			changed = append(changed, ChangedPath{Path: p, Kind: ChangeModified})
		}
	}

	if opts.IncludeHunks || len(changed) <= HunkLazyThreshold {
		if err := attachHunks(blobs, oldFiles, newFiles, changed); err != nil {
			return DiffResult{}, err
		}
	}
	return DiffResult{ChangedPaths: changed}, nil
}

// unionPaths returns the sorted union of both path sets.
func unionPaths(a, b map[string]Hash) []string {
	seen := make(map[string]struct{}, len(a)+len(b))
	for p := range a {
		seen[p] = struct{}{}
	}
	for p := range b {
		seen[p] = struct{}{}
	}
	out := make([]string, 0, len(seen))
	for p := range seen {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// attachHunks fills in the hunks for each changed path.
//
// Added and removed files get hunks too: the UI shows them as an all-insert or
// all-delete block, which is what `git diff` does and what keeps a one-file
// preview identical to the terminal.
func attachHunks(blobs BlobReader, oldFiles, newFiles map[string]Hash, changed []ChangedPath) error {
	for i := range changed {
		cp := &changed[i]
		var oldLines, newLines []string
		if h, ok := oldFiles[cp.Path]; ok {
			data, err := blobs.ReadBlob(h)
			if err != nil {
				return fmt.Errorf("%w: blob %x: %v", ErrMissingHistory, h, err)
			}
			oldLines = splitLines(data)
		}
		if h, ok := newFiles[cp.Path]; ok {
			data, err := blobs.ReadBlob(h)
			if err != nil {
				return fmt.Errorf("%w: blob %x: %v", ErrMissingHistory, h, err)
			}
			newLines = splitLines(data)
		}
		cp.Hunks = Hunks(oldLines, newLines)
	}
	return nil
}

// splitLines splits content into lines, keeping the trailing-newline
// distinction as a final empty element.
//
// A file ending in "\n" is not "one more empty line" than a file that does not;
// modelling it as such is the classic off-by-one that makes a diff report a
// spurious change. splitLines preserves the information by emitting an explicit
// terminator marker on the last line instead.
func splitLines(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	s := string(b)
	lines := strings.Split(s, "\n")
	if strings.HasSuffix(s, "\n") {
		// Drop the trailing empty element produced by the final newline.
		lines = lines[:len(lines)-1]
		for i := range lines {
			lines[i] += "\n"
		}
		return lines
	}
	for i := 0; i < len(lines)-1; i++ {
		lines[i] += "\n"
	}
	return lines
}

// Hunks computes unified hunks with lineContext lines of context.
//
// This is the git-shaped hunk IR backend.md §1.5 pins; the plan is to swap the
// Myers core for go-udiff later (see README.md). The public shape does not
// change when that happens, which is the point of computing hunks into this
// struct rather than emitting text.
func Hunks(oldLines, newLines []string) []Hunk {
	ops := myersDiff(oldLines, newLines)
	if len(ops) == 0 {
		return nil
	}
	return groupHunks(ops)
}

// editOp is one element of an edit script.
type editOp struct {
	Kind byte // ' ' equal, '-' delete, '+' insert
	Text string
}

// myersDiff computes a shortest edit script with Myers' O(ND) algorithm.
//
// Written here rather than taken from a dependency: go-udiff adoption is deferred
// (README.md), and the algorithm is small enough that owning it keeps the hunk
// shape stable across that swap.
//
// # Why a map rather than a V array
//
// The textbook formulation stores V in an array indexed by diagonal, but "not
// yet reached" and "reached at x = 0" are different states, and a zeroed array
// conflates them: the greedy loop then follows diagonals that no path can
// reach, producing a script that replays correctly but is not minimal. A map
// makes reachability explicit, which matters more than the constant factor at
// diff sizes bounded by eh.reconstruct's 2 MiB cap.
func myersDiff(a, b []string) []editOp {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return nil
	}
	maxD := n + m
	v := map[int]int{1: 0}
	trace := make([]map[int]int, 0, maxD+1)

	for d := 0; d <= maxD; d++ {
		// trace[d] is V as it stood after depth d-1, which is what the
		// backtrack needs to find depth d's predecessor.
		trace = append(trace, cloneIntMap(v))

		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && lane(v, k-1) < lane(v, k+1)) {
				x = lane(v, k+1) // down: an insertion
			} else {
				x = lane(v, k-1) + 1 // right: a deletion
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[k] = x
			if x >= n && y >= m {
				return backtrack(trace, a, b, d)
			}
		}
	}
	// Unreachable: d = n+m always terminates with a full path.
	panic("eh: myersDiff failed to terminate")
}

// unreachableLane is the value a diagonal carries before any path reaches it.
// Negating it keeps `lane` total without introducing a second return value.
const unreachableLane = -1

// lane returns the furthest x reached on diagonal k, or unreachableLane.
func lane(v map[int]int, k int) int {
	if x, ok := v[k]; ok {
		return x
	}
	return unreachableLane
}

// cloneIntMap copies a diagonal map so the trace is not aliased by later writes.
func cloneIntMap(v map[int]int) map[int]int {
	out := make(map[int]int, len(v))
	for k, x := range v {
		out[k] = x
	}
	return out
}

// backtrack reconstructs the edit script from the recorded traces.
//
// For each depth, the predecessor diagonal gives (prevX, prevY); one edit step
// leads to the snake's start, and the snake runs diagonally to the current
// position. Emitting the snake backwards then reversing is cheaper than
// prepending.
func backtrack(trace []map[int]int, a, b []string, d int) []editOp {
	var reversed []editOp
	x, y := len(a), len(b)

	for depth := d; depth > 0; depth-- {
		v := trace[depth]
		k := x - y

		var prevK int
		if k == -depth || (k != depth && lane(v, k-1) < lane(v, k+1)) {
			prevK = k + 1
		} else {
			prevK = k - 1
		}
		prevX := lane(v, prevK)
		prevY := prevX - prevK

		// Where the snake begins: just after the single edit step.
		var midX, midY int
		if prevK == k-1 {
			midX, midY = prevX+1, prevY // the edit deleted a[prevX]
		} else {
			midX, midY = prevX, prevY+1 // the edit inserted b[prevY]
		}
		for x > midX && y > midY {
			x--
			y--
			reversed = append(reversed, editOp{Kind: ' ', Text: a[x]})
		}
		if prevK == k-1 {
			reversed = append(reversed, editOp{Kind: '-', Text: a[prevX]})
		} else {
			reversed = append(reversed, editOp{Kind: '+', Text: b[prevY]})
		}
		x, y = prevX, prevY
	}

	// The leading diagonal run before the first edit.
	for x > 0 && y > 0 {
		x--
		y--
		reversed = append(reversed, editOp{Kind: ' ', Text: a[x]})
	}
	reverseOps(reversed)
	return reversed
}

// reverseOps reverses an edit-op slice in place.
func reverseOps(ops []editOp) {
	for i, j := 0, len(ops)-1; i < j; i, j = i+1, j-1 {
		ops[i], ops[j] = ops[j], ops[i]
	}
}

// groupHunks turns a flat edit script into unified hunks with context.
func groupHunks(ops []editOp) []Hunk {
	var hunks []Hunk
	i := 0
	for i < len(ops) {
		// Skip leading equal runs that are not near a change.
		if ops[i].Kind == ' ' {
			i++
			continue
		}
		start := max(0, i-lineContext)
		// Extend until the next change is more than 2*context equal lines away.
		end := i
		for end < len(ops) {
			if ops[end].Kind != ' ' {
				end++
				continue
			}
			runStart := end
			for end < len(ops) && ops[end].Kind == ' ' {
				end++
			}
			if end < len(ops) && end-runStart <= 2*lineContext {
				continue
			}
			// Trim the trailing context of this hunk.
			end = min(end, runStart+lineContext)
			break
		}
		hunks = append(hunks, buildHunk(ops, start, end))
		i = end
	}
	return hunks
}

// buildHunk materializes one hunk from ops[start:end].
func buildHunk(ops []editOp, start, end int) Hunk {
	// Line numbers are 1-based; count the lines consumed before start.
	oldLine, newLine := 1, 1
	for i := 0; i < start; i++ {
		switch ops[i].Kind {
		case ' ':
			oldLine++
			newLine++
		case '-':
			oldLine++
		case '+':
			newLine++
		}
	}

	h := Hunk{OldStart: oldLine, NewStart: newLine}
	for i := start; i < end; i++ {
		op := ops[i]
		h.Lines = append(h.Lines, string(op.Kind)+strings.TrimSuffix(op.Text, "\n"))
		switch op.Kind {
		case ' ':
			h.OldLines++
			h.NewLines++
		case '-':
			h.OldLines++
		case '+':
			h.NewLines++
		}
	}
	// Git prints a zero-length range's start as the line BEFORE the change.
	if h.OldLines == 0 {
		h.OldStart--
	}
	if h.NewLines == 0 {
		h.NewStart--
	}
	return h
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
