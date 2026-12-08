package history

import (
	"fmt"
	"sort"
	"strings"
)

const (
	HunkLazyThreshold = 50

	lineContext = 3
)

const (
	ChangeAdded    = "added"
	ChangeRemoved  = "removed"
	ChangeModified = "modified"
)

type Hunk struct {
	OldStart int      `json:"old_start"`
	OldLines int      `json:"old_lines"`
	NewStart int      `json:"new_start"`
	NewLines int      `json:"new_lines"`
	Lines    []string `json:"lines"`
}

type ChangedPath struct {
	Path  string `json:"path"`
	Kind  string `json:"kind"`
	Hunks []Hunk `json:"hunks,omitempty"`
}

type DiffResult struct {
	ChangedPaths []ChangedPath `json:"changed_paths"`
}

type DiffOptions struct {
	IncludeHunks bool
}

func Diff(trees TreeLoader, blobs BlobReader, a, b Hash, opts DiffOptions) (DiffResult, error) {
	oldFiles, err := FlattenTree(trees, a)
	if err != nil {
		return DiffResult{}, fmt.Errorf("history: diff base: %w", err)
	}
	newFiles, err := FlattenTree(trees, b)
	if err != nil {
		return DiffResult{}, fmt.Errorf("history: diff target: %w", err)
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

func attachHunks(blobs BlobReader, oldFiles, newFiles map[string]Hash, changed []ChangedPath) error {
	for i := range changed {
		cp := &changed[i]
		var oldLines, newLines []string
		if h, ok := oldFiles[cp.Path]; ok {
			data, err := blobs.ReadBlob(h)
			if err != nil {
				return fmt.Errorf("%w: blob %x: %w", ErrMissingHistory, h, err)
			}
			oldLines = splitLines(data)
		}
		if h, ok := newFiles[cp.Path]; ok {
			data, err := blobs.ReadBlob(h)
			if err != nil {
				return fmt.Errorf("%w: blob %x: %w", ErrMissingHistory, h, err)
			}
			newLines = splitLines(data)
		}
		cp.Hunks = Hunks(oldLines, newLines)
	}
	return nil
}

func splitLines(b []byte) []string {
	if len(b) == 0 {
		return nil
	}
	s := string(b)
	lines := strings.Split(s, "\n")
	if strings.HasSuffix(s, "\n") {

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

func Hunks(oldLines, newLines []string) []Hunk {
	ops := myersDiff(oldLines, newLines)
	if len(ops) == 0 {
		return nil
	}
	return groupHunks(ops)
}

type editOp struct {
	Kind byte
	Text string
}

func myersDiff(a, b []string) []editOp {
	n, m := len(a), len(b)
	if n == 0 && m == 0 {
		return nil
	}
	maxD := n + m
	v := map[int]int{1: 0}
	trace := make([]map[int]int, 0, maxD+1)

	for d := 0; d <= maxD; d++ {

		trace = append(trace, cloneIntMap(v))

		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && lane(v, k-1) < lane(v, k+1)) {
				x = lane(v, k+1)
			} else {
				x = lane(v, k-1) + 1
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

	panic("history: myersDiff failed to terminate")
}

const unreachableLane = -1

func lane(v map[int]int, k int) int {
	if x, ok := v[k]; ok {
		return x
	}
	return unreachableLane
}

func cloneIntMap(v map[int]int) map[int]int {
	out := make(map[int]int, len(v))
	for k, x := range v {
		out[k] = x
	}
	return out
}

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

		var midX, midY int
		if prevK == k-1 {
			midX, midY = prevX+1, prevY
		} else {
			midX, midY = prevX, prevY+1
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

	for x > 0 && y > 0 {
		x--
		y--
		reversed = append(reversed, editOp{Kind: ' ', Text: a[x]})
	}
	reverseOps(reversed)
	return reversed
}

func reverseOps(ops []editOp) {
	for i, j := 0, len(ops)-1; i < j; i, j = i+1, j-1 {
		ops[i], ops[j] = ops[j], ops[i]
	}
}

func groupHunks(ops []editOp) []Hunk {
	var hunks []Hunk
	i := 0
	for i < len(ops) {

		if ops[i].Kind == ' ' {
			i++
			continue
		}
		start := max(0, i-lineContext)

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

			end = min(end, runStart+lineContext)
			break
		}
		hunks = append(hunks, buildHunk(ops, start, end))
		i = end
	}
	return hunks
}

func buildHunk(ops []editOp, start, end int) Hunk {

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
