// Heavy deterministic + soak invariants. The fuzz targets in fuzz_test.go
// explore *arbitrary* bytes; these build structured-but-random chains at high
// volume so a plain `go test -count=N` run already exercises thousands of
// cases without waiting for the fuzzer to grow its corpus.
//
// Every builder here is a pure function of its (optional) seed, so a failure is
// reproducible from the failing input alone.

package main

import (
	"fmt"
	"math/rand"
	"reflect"
	"sync"
	"testing"
)

func fzCopyMap(m map[string]string) map[string]string {
	out := make(map[string]string, len(m))
	for k, v := range m {
		out[k] = v
	}
	return out
}

// fzByteReader consumes a fuzz byte slice sequentially. Out-of-range reads
// return zero so short inputs still build a (degenerate) chain deterministically.
type fzByteReader struct {
	data []byte
	pos  int
}

func (r *fzByteReader) byte() byte {
	if r.pos >= len(r.data) {
		return 0
	}
	b := r.data[r.pos]
	r.pos++
	return b
}

func (r *fzByteReader) u32() uint32 {
	var v uint32
	for i := 0; i < 4; i++ {
		v |= uint32(r.byte()) << (8 * uint(i))
	}
	return v
}

// fzBuildChain grows a random-but-valid chain from a PRNG: frame 0 is always an
// anchor; later frames are either checkpoints (copy of current state) or single
// deltas whose Forward/Backward columns are exact inverses and consistent with
// the running world. This guarantees the only way a Seek/FrameFilesAll mismatch
// can appear is a real bug, not a malformed chain.
func fzBuildChain(r *rand.Rand) []SnapshotRecord {
	const maxFrames = 64
	n := 1 + r.Intn(maxFrames)
	frames := make([]SnapshotRecord, 0, n)
	state := map[string]string{}
	state["a.md"] = fmt.Sprintf("b%d", r.Int())
	frames = append(frames, SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot,
		ID:    fmt.Sprintf("seed%d", r.Int()),
		Files: fzCopyMap(state),
	})
	paths := []string{"a.md"}
	for i := 1; i < n; i++ {
		if r.Intn(5) == 0 { // checkpoint: replay cache, not a new fact
			frames = append(frames, SnapshotRecord{
				V: FormatVersion, Kind: KindSnapshot,
				ID:    fmt.Sprintf("ck%d", r.Int()),
				Files: fzCopyMap(state),
			})
			continue
		}
		var p string
		if len(paths) > 0 && r.Intn(3) != 0 {
			p = paths[r.Intn(len(paths))]
		} else {
			p = fmt.Sprintf("f%d.md", r.Int())
			paths = append(paths, p)
		}
		before := state[p]
		after := fmt.Sprintf("b%d-%d", i, r.Int())
		fwd := Change{Path: p, Before: before, After: after}
		state[p] = after
		frames = append(frames, SnapshotRecord{
			V: FormatVersion, Kind: KindSnapshot,
			ID:       fmt.Sprintf("d%d", r.Int()),
			Forward:  []Change{fwd},
			Backward: []Change{fwd.Invert()},
		})
	}
	return frames
}

// fzDecodeChain is the fuzz-facing twin of fzBuildChain: it derives the chain
// purely from the fuzz byte slice, so a crasher reproduces on re-run.
func fzDecodeChain(data []byte) []SnapshotRecord {
	if len(data) < 1 {
		return nil
	}
	r := &fzByteReader{data: data}
	n := int(r.byte())%48 + 1
	frames := make([]SnapshotRecord, 0, n)
	state := map[string]string{}
	state["a.md"] = fmt.Sprintf("b%d", r.u32())
	frames = append(frames, SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot,
		ID:    fmt.Sprintf("seed%d", r.u32()),
		Files: fzCopyMap(state),
	})
	paths := []string{"a.md"}
	for i := 1; i < n; i++ {
		if r.byte()%5 == 0 {
			frames = append(frames, SnapshotRecord{
				V: FormatVersion, Kind: KindSnapshot,
				ID:    fmt.Sprintf("ck%d", r.u32()),
				Files: fzCopyMap(state),
			})
			continue
		}
		var p string
		if len(paths) > 0 && r.byte()%3 != 0 {
			p = paths[int(r.byte())%len(paths)]
		} else {
			p = fmt.Sprintf("f%d", r.u32())
			paths = append(paths, p)
		}
		before := state[p]
		after := fmt.Sprintf("b%d", r.u32())
		fwd := Change{Path: p, Before: before, After: after}
		state[p] = after
		frames = append(frames, SnapshotRecord{
			V: FormatVersion, Kind: KindSnapshot,
			ID:       fmt.Sprintf("d%d", r.u32()),
			Forward:  []Change{fwd},
			Backward: []Change{fwd.Invert()},
		})
	}
	return frames
}

// fzReferenceReplay is the authoritative recomputation: from frame 0 forward,
// resetting at each anchor. Both Seek (bidirectional) and FrameFilesAll (single
// forward scan) must agree with it for every target.
func fzReferenceReplay(frames []SnapshotRecord, target int) map[string]string {
	out := map[string]string{}
	for i := 0; i <= target; i++ {
		f := frames[i]
		if f.Files != nil {
			out = fzCopyMap(f.Files)
			continue
		}
		for _, ch := range f.Forward {
			applyChange(out, ch)
		}
	}
	return out
}

// fzApplyEditCommand reconstructs a string from a minimalEdit command. The loss
// of minimalEdit is the property under test: before -> cmd -> after must be
// identity for *every* before/after pair Go's fuzzer can throw at it.
func fzApplyEditCommand(before string, c EditCommand) string {
	switch c.Kind {
	case "insert":
		return before[:c.At] + c.New + before[c.At:]
	case "delete":
		return before[:c.At] + before[c.At+len(c.Old):]
	case "replace":
		return before[:c.At] + c.New + before[c.At+len(c.Old):]
	default:
		return before
	}
}

// TestSeekFrameAgreementHeavy: 1000 random chains × up to 64 targets each —
// three-way agreement between Seek, FrameFilesAll, and the reference replay.
func TestSeekFrameAgreementHeavy(t *testing.T) {
	for iter := 0; iter < 1000; iter++ {
		frames := fzBuildChain(rand.New(rand.NewSource(int64(iter + 1))))
		j := &Journal{snapshots: frames}
		all := j.FrameFilesAll()
		if len(all) != len(frames) {
			t.Fatalf("iter %d: FrameFilesAll len %d != %d", iter, len(all), len(frames))
		}
		for target := 0; target < len(frames); target++ {
			got, _, err := j.Seek(target)
			if err != nil {
				t.Fatalf("iter %d target %d seek err: %v", iter, target, err)
			}
			want := fzReferenceReplay(frames, target)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("iter %d target %d: Seek disagrees with reference replay", iter, target)
			}
			if !reflect.DeepEqual(all[target], want) {
				t.Fatalf("iter %d target %d: FrameFilesAll disagrees with reference replay", iter, target)
			}
			if !reflect.DeepEqual(got, all[target]) {
				t.Fatalf("iter %d target %d: Seek disagrees with FrameFilesAll", iter, target)
			}
		}
	}
}

// TestConcurrentEditsStress: 4 rounds × 512 goroutines hammering one path
// through the single-owner command loop. The chain must stay strictly linear
// (no fork, no lost update) no matter how the scheduler interleaves the sends.
func TestConcurrentEditsStress(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1 })
	if err != nil {
		t.Fatalf("open server: %v", err)
	}
	defer server.Close()

	before := len(server.Journal.Snapshots())
	const rounds, n = 4, 512
	for r := 0; r < rounds; r++ {
		var wg sync.WaitGroup
		for i := 0; i < n; i++ {
			wg.Add(1)
			go func(r, i int) {
				defer wg.Done()
				_, _ = server.dispatch("input", "shared.md",
					fmt.Sprintf("round%d edit%d\n", r, i))
			}(r, i)
		}
		wg.Wait()
	}

	frames := server.Journal.Snapshots()
	if len(frames) != before+rounds*n {
		t.Fatalf("expected %d frames, got %d (a concurrent append was lost or duplicated)",
			before+rounds*n, len(frames))
	}
	children := map[string]int{}
	for _, f := range frames {
		if f.Parent != "" {
			children[f.Parent]++
		}
	}
	for p, c := range children {
		if c > 1 {
			t.Fatalf("parent %s has %d children — fork detected under concurrency", ShortID(p), c)
		}
	}
}
