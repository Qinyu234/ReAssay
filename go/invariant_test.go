package main

import (
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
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
		if r.Intn(5) == 0 {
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

func verifyChain() []SnapshotRecord {
	first := Change{Path: "a.md", Before: "blob-a0", After: "blob-a1"}
	second := Change{Path: "notes.md", After: "blob-n1"}
	third := Change{Path: "go/store.go", Before: "blob-g0", After: "blob-g1"}
	seedFiles := map[string]string{"a.md": "blob-a0", "go/store.go": "blob-g0"}
	seed := SnapshotRecord{V: FormatVersion, Kind: KindSnapshot,
		ID: SnapshotID("", seedFiles), Origin: "seed", Files: seedFiles}
	f1 := SnapshotRecord{V: FormatVersion, Kind: KindSnapshot, Parent: seed.ID, Instruction: "edit a",
		ID:      DeltaID(seed.ID, []Change{first}, []Change{first.Invert()}, "edit a"),
		Forward: []Change{first}, Backward: []Change{first.Invert()}}
	f2 := SnapshotRecord{V: FormatVersion, Kind: KindSnapshot, Parent: f1.ID,
		ID:      DeltaID(f1.ID, []Change{second}, []Change{second.Invert()}, ""),
		Forward: []Change{second}, Backward: []Change{second.Invert()}}
	f3 := SnapshotRecord{V: FormatVersion, Kind: KindSnapshot, Parent: f2.ID,
		ID:      DeltaID(f2.ID, []Change{third}, []Change{third.Invert()}, ""),
		Forward: []Change{third}, Backward: []Change{third.Invert()}}
	return []SnapshotRecord{seed, f1, f2, f3}
}

func verifyCheckpointChain() []SnapshotRecord {
	frames := verifyChain()
	world := map[string]string{"a.md": "blob-a1", "go/store.go": "blob-g1", "notes.md": "blob-n1"}
	parent := frames[len(frames)-1].ID
	return append(frames, SnapshotRecord{V: FormatVersion, Kind: KindSnapshot,
		ID: SnapshotID(parent, world), Parent: parent, Origin: "checkpoint", Files: world})
}

func hasIssue(res VerifyResult, code string) bool {
	for _, issue := range res.Issues {
		if issue.Code == code {
			return true
		}
	}
	return false
}

func TestVerifyCleanChain(t *testing.T) {
	res := (&Journal{snapshots: verifyChain()}).Verify(nil)
	if !res.OK() {
		t.Fatalf("clean chain must verify, got %+v", res.Issues)
	}
	if res.Frames != 4 {
		t.Fatalf("expected 4 frames, got %d", res.Frames)
	}
}

func TestVerifyCorePathChanged(t *testing.T) {
	j := &Journal{snapshots: verifyChain()}
	for _, paths := range [][]string{{"go"}, {"go/store.go"}, {"a.md"}} {
		if !hasIssue(j.Verify(paths), IssueCoreCode) {
			t.Fatalf("core path %v must be reported", paths)
		}
	}
	if hasIssue(j.Verify([]string{"docs"}), IssueCoreCode) {
		t.Fatal("an unrelated protected path must not match")
	}
}

func TestVerifyParentBreak(t *testing.T) {
	frames := verifyChain()
	frames[2].Parent = "bogus"
	if !hasIssue((&Journal{snapshots: frames}).Verify(nil), IssueParent) {
		t.Fatal("a broken parent link must be reported")
	}
}

func TestVerifyInverseMismatch(t *testing.T) {
	frames := verifyChain()
	frames[1].Backward = []Change{{Path: "a.md", Before: "blob-a1", After: "wrong"}}
	res := (&Journal{snapshots: frames}).Verify(nil)
	if !hasIssue(res, IssueInverse) || !hasIssue(res, IssueReplay) {
		t.Fatalf("a broken inverse must report inverse and replay divergence, got %+v", res.Issues)
	}
}

func TestVerifyForwardBeforeMismatch(t *testing.T) {
	frames := verifyChain()
	frames[1].Forward = []Change{{Path: "a.md", Before: "wrong", After: "blob-a1"}}
	frames[1].Backward = []Change{frames[1].Forward[0].Invert()}
	if !hasIssue((&Journal{snapshots: frames}).Verify(nil), IssueBefore) {
		t.Fatal("a forward change claiming the wrong prior blob must be reported")
	}
}

func TestVerifyCheckpointFrame(t *testing.T) {
	frames := verifyCheckpointChain()
	if !(&Journal{snapshots: frames}).Verify(nil).OK() {
		t.Fatal("a plain checkpoint frame must verify")
	}
	last := len(frames) - 1
	frames[last].Forward = []Change{{Path: "a.md", Before: "blob-a1", After: "blob-a2"}}
	if !hasIssue((&Journal{snapshots: frames}).Verify(nil), IssueCheckpointConflict) {
		t.Fatal("a checkpoint carrying delta columns must be reported")
	}
}

func TestVerifyIsReadOnly(t *testing.T) {
	j := &Journal{snapshots: verifyChain()}
	if !hasIssue(j.Verify([]string{"go"}), IssueCoreCode) {
		t.Fatal("core path check did not run")
	}
	if len(j.snapshots) != 4 || j.snapshots[1].Backward[0].After != "blob-a0" || j.projected != nil {
		t.Fatal("Verify mutated journal state")
	}
}

func TestVerifyFrameCommitment(t *testing.T) {
	frames := verifyChain()
	frames[1].Forward[0].After = "blob-forged"
	frames[1].Backward[0].Before = "blob-forged"
	if !hasIssue((&Journal{snapshots: frames}).Verify(nil), IssueCommitment) {
		t.Fatal("a delta frame whose content no longer matches its id must be reported")
	}
	seed := verifyChain()
	seed[0].Files["a.md"] = "blob-forged"
	if !hasIssue((&Journal{snapshots: seed}).Verify(nil), IssueCommitment) {
		t.Fatal("a checkpoint whose files no longer match its id must be reported")
	}
}

func TestVerifyCheckpointMustMatchRebuiltWorld(t *testing.T) {
	frames := verifyCheckpointChain()
	j := &Journal{snapshots: frames}
	if !j.Verify(nil).OK() {
		t.Fatalf("a checkpoint equal to the rebuilt world must verify, got %+v", j.Verify(nil).Issues)
	}
	frames[len(frames)-1].Files["a.md"] = "blob-forged"
	res := (&Journal{snapshots: frames}).Verify(nil)
	if !hasIssue(res, IssueAnchor) || !hasIssue(res, IssueCommitment) {
		t.Fatalf("a forged checkpoint must break both the anchor and its commitment, got %+v", res.Issues)
	}
}

func TestRebuildMatchesProjectedState(t *testing.T) {
	j := &Journal{snapshots: verifyChain()}
	world := j.Rebuild()
	want := map[string]string{"a.md": "blob-a1", "go/store.go": "blob-g1", "notes.md": "blob-n1"}
	if !sameFiles(world, want) {
		t.Fatalf("rebuild must restore the world from the anchor and forward deltas, got %+v", world)
	}
	j.projected = copyFiles(world)
	res := j.Verify(nil)
	if !res.Rebuilt || !res.OK() {
		t.Fatalf("a projected state equal to the rebuild must verify, got %+v", res.Issues)
	}
	j.projected["a.md"] = "blob-forged"
	res = j.Verify(nil)
	if !hasIssue(res, IssueRebuild) {
		t.Fatalf("a projected state that bypassed the journal must be reported, got %+v", res.Issues)
	}
}

func TestVerifyCannotDetectFullChainRecompute(t *testing.T) {
	frames := verifyChain()
	frames[1].Forward[0].After = "blob-forged"
	frames[1].Backward[0].Before = "blob-forged"
	for i := 1; i < len(frames); i++ {
		if i > 1 {
			frames[i].Parent = frames[i-1].ID
		}
		frames[i].ID = frameCommitment(frames[i])
	}
	if res := (&Journal{snapshots: frames}).Verify(nil); !res.OK() {
		t.Fatalf("in-chain hashes are not a trust root; a fully recomputed chain must still verify, got %+v", res.Issues)
	}
}

func TestLoadSettingsCorePaths(t *testing.T) {
	dir := t.TempDir()
	data := []byte(`{"external_veto":["app.t3@v1"],"core_paths":["go","go/store.go"]}`)
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), data, 0o644); err != nil {
		t.Fatalf("write settings: %v", err)
	}
	s, err := loadSettings(dir)
	if err != nil {
		t.Fatalf("load settings: %v", err)
	}
	if len(s.CorePaths) != 2 || s.CorePaths[0] != "go" || len(s.ExternalVeto) != 1 {
		t.Fatalf("settings did not deserialize, got %+v", s)
	}
}

func TestProtectedPathRequiresDirectoryBoundary(t *testing.T) {
	if protectedPath("gopher.md", []string{"go"}) {
		t.Fatal("a bare string prefix must not make a protected directory")
	}
	if protectedPath("goose/store.go", []string{"go"}) {
		t.Fatal("a sibling directory sharing the prefix must not match")
	}
	for _, p := range []string{"go", "go/"} {
		if !protectedPath("go/store.go", []string{p}) {
			t.Fatalf("a file inside %q must match", p)
		}
	}
	if !protectedPath("go/store.go", []string{"go/store.go"}) {
		t.Fatal("an exact path must match")
	}
}

func TestStateViewReportsCorePathChanges(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1 })
	if err != nil {
		t.Fatalf("open server: %v", err)
	}
	defer server.Close()
	server.Settings.CorePaths = []string{"a.md"}
	if _, err := server.dispatch("input", "a.md", "changed\n"); err != nil {
		t.Fatalf("dispatch: %v", err)
	}
	view := server.assayView()
	if !hasIssue(view.Verify, IssueCoreCode) {
		t.Fatalf("state view must report a core path change, got %+v", view.Verify.Issues)
	}
}
