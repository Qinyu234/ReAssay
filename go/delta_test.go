// Contracts for the delta-first storage model. The point of maintaining
// forward/backward columns is that a frame does NOT need a full file table.

package main

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strings"
	"testing"
)

// Only the anchor frame may carry `files`. Every later frame must carry both
// delta columns, and backward must be the strict inverse of forward.
func TestFramesStoreDeltasNotFullFileTables(t *testing.T) {
	ts, server := testHTTPServer(t)
	for _, body := range []string{"first edit\n", "second edit\n"} {
		postFormNoRedirect(t, ts, "/ui/edit/save", url.Values{
			"path": {"a.md"}, "body": {body},
		})
	}
	raw, err := os.ReadFile(server.Journal.Path())
	if err != nil {
		t.Fatal(err)
	}
	anchors, deltas := 0, 0
	for _, line := range strings.Split(string(raw), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var frame struct {
			Kind     string            `json:"kind"`
			Files    map[string]string `json:"files"`
			Forward  []Change          `json:"forward"`
			Backward []Change          `json:"backward"`
		}
		if err := json.Unmarshal([]byte(line), &frame); err != nil {
			t.Fatal(err)
		}
		if frame.Kind != KindSnapshot {
			continue
		}
		if frame.Files != nil {
			anchors++
			continue
		}
		deltas++
		if len(frame.Forward) != 1 || len(frame.Backward) != 1 {
			t.Fatalf("a delta frame needs both columns, got forward=%d backward=%d", len(frame.Forward), len(frame.Backward))
		}
		if got, want := frame.Backward[0], frame.Forward[0].Invert(); got != want {
			t.Fatalf("backward must invert forward: got %+v want %+v", got, want)
		}
	}
	if anchors != 1 || deltas != 2 {
		t.Fatalf("one anchor + two delta frames expected, got anchors=%d deltas=%d", anchors, deltas)
	}
}

// Gateway.open semantics: the current world is rebuilt by replaying forward.
// Restarting from the same state root must produce exactly the same projection.
func TestForwardReplayRebuildsTheWorld(t *testing.T) {
	root := t.TempDir()
	server, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	seed := server.Journal.Snapshots()[0]
	fresh, err := server.Store.Put([]byte("edited bytes\n"))
	if err != nil {
		t.Fatal(err)
	}
	forward := Change{Path: "a.md", Before: seed.Files["a.md"], After: fresh}
	backward := forward.Invert()
	seedBody, err := server.Store.Get(seed.Files["a.md"])
	if err != nil {
		t.Fatal(err)
	}
	instruction := EditInstruction("a.md", minimalEdit(string(seedBody), "edited bytes\n"))
	if err := server.Journal.Append(SnapshotRecord{
		V: FormatVersion, Kind: KindSnapshot,
		ID: DeltaID(seed.ID, []Change{forward}, []Change{backward}, instruction),
		Parent: seed.ID, At: 1001, Origin: "edit", Instruction: instruction,
		Forward: []Change{forward}, Backward: []Change{backward},
	}); err != nil {
		t.Fatal(err)
	}
	want := server.Journal.Projected()

	reopened, err := OpenServer(root, "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	if got := reopened.Journal.Projected(); !reflect.DeepEqual(got, want) {
		t.Fatalf("replay must rebuild the same world\ngot  %v\nwant %v", got, want)
	}
	if got := reopened.Journal.FrameFiles(1); !reflect.DeepEqual(got, want) {
		t.Fatalf("frame 1 replay must match the projection, got %v", got)
	}
}

// commands.py: "no_change 会在前面都处理掉". Content addressing makes an
// unchanged save produce the same blob id, so it must not append a frame.
func TestNoChangeDoesNotEnterTheTwoColumns(t *testing.T) {
	ts, server := testHTTPServer(t)
	seed := server.Journal.Projected()
	raw, err := server.Store.Get(seed["a.md"])
	if err != nil {
		t.Fatal(err)
	}
	status, location := postFormNoRedirect(t, ts, "/ui/edit/save", url.Values{
		"path": {"a.md"}, "body": {string(raw)},
	})
	if status != http.StatusSeeOther || !strings.Contains(location, "nochange=1") {
		t.Fatalf("an unchanged save must be refused cleanly, got %d %q", status, location)
	}
	if got := len(server.Journal.Snapshots()); got != 1 {
		t.Fatalf("no_change must not append a frame, got %d", got)
	}
	for _, frame := range server.Journal.Snapshots() {
		if len(frame.Forward) != 0 || len(frame.Backward) != 0 {
			t.Fatalf("no_change must not enter either column: %+v", frame)
		}
	}
}

func TestBackwardInvertsForward(t *testing.T) {
	world := map[string]string{"a.md": "old"}
	forward := Change{Path: "a.md", Before: "old", After: "new"}
	applyChange(world, forward)
	if world["a.md"] != "new" {
		t.Fatal("forward must move the world")
	}
	applyChange(world, forward.Invert())
	if world["a.md"] != "old" {
		t.Fatal("the inverse must restore the exact prior blob")
	}

	added := Change{Path: "new.md", After: "blob"}
	applyChange(world, added)
	if _, ok := world["new.md"]; !ok {
		t.Fatal("an addition must appear")
	}
	applyChange(world, added.Invert())
	if _, ok := world["new.md"]; ok {
		t.Fatal("the inverse of an addition is a removal")
	}
}

func TestDeltaIDDependsOnBothColumnsAndParent(t *testing.T) {
	forward := []Change{{Path: "a.md", Before: "x", After: "y"}}
	backward := []Change{forward[0].Invert()}
	base := DeltaID("parent", forward, backward, "instruction")
	if base != DeltaID("parent", forward, backward, "instruction") {
		t.Fatal("a frame id must be deterministic")
	}
	if base == DeltaID("other-parent", forward, backward, "instruction") {
		t.Fatal("the parent must enter the fingerprint")
	}
	if base == DeltaID("parent", forward, []Change{{Path: "a.md", Before: "y", After: "z"}}, "instruction") {
		t.Fatal("backward must enter the fingerprint")
	}
	if base == DeltaID("parent", forward, backward, "other instruction") {
		t.Fatal("the instruction must enter the fingerprint")
	}
}
