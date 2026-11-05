// Time travel = find the nearest checkpoint, then replay forward or backward
// whichever way is shorter. Edit = auto-recorded instruction-level deltas with
// one-step undo. Both are original Python-face semantics, not new inventions.

package main

import (
	"net/http"
	"net/url"
	"reflect"
	"strings"
	"testing"
)

func pureForward(frames []SnapshotRecord, target int) map[string]string {
	out := map[string]string{}
	for i := 0; i <= target; i++ {
		frame := frames[i]
		if frame.Files != nil {
			out = make(map[string]string, len(frame.Files))
			for key, blob := range frame.Files {
				out[key] = blob
			}
			continue
		}
		for _, change := range frame.Forward {
			applyChange(out, change)
		}
	}
	return out
}

func TestSeekChoosesNearestCheckpointInBothDirections(t *testing.T) {
	ts, server := testHTTPServer(t)
	// chain: 0 anchor, 1-2 edits, 3 checkpoint, 4-5 edits, 6 checkpoint
	for i := 0; i < 2; i++ {
		postFormNoRedirect(t, ts, "/ui/edit/save", url.Values{
			"path": {"a.md"}, "body": {"step one " + string(rune('a'+i)) + "\n"},
		})
	}
	postFormNoRedirect(t, ts, "/ui/edit/checkpoint", url.Values{"path": {"a.md"}})
	for i := 0; i < 2; i++ {
		postFormNoRedirect(t, ts, "/ui/edit/save", url.Values{
			"path": {"a.md"}, "body": {"step two " + string(rune('a'+i)) + "\n"},
		})
	}
	postFormNoRedirect(t, ts, "/ui/edit/checkpoint", url.Values{"path": {"a.md"}})

	frames := server.Journal.Snapshots()
	if len(frames) != 7 {
		t.Fatalf("expected a 7-frame chain, got %d", len(frames))
	}
	for _, tc := range []struct {
		target, anchor int
		dir            string
		steps          int
	}{
		{1, 0, "forward", 1},
		{4, 3, "forward", 1},
		{5, 6, "backward", 1},
	} {
		files, plan, err := server.Journal.Seek(tc.target)
		if err != nil {
			t.Fatal(err)
		}
		if plan.Anchor != tc.anchor || plan.Dir != tc.dir || plan.Steps != tc.steps {
			t.Errorf("seek %d: got %+v, want anchor=%d dir=%s steps=%d",
				tc.target, plan, tc.anchor, tc.dir, tc.steps)
		}
		if want := pureForward(frames, tc.target); !reflect.DeepEqual(files, want) {
			t.Errorf("seek %d must agree with a pure forward replay\ngot  %v\nwant %v", tc.target, files, want)
		}
	}
	_, fragment := getBody(t, ts, "/ui/step?i=5")
	if !strings.Contains(fragment, "backward") || !strings.Contains(fragment, "nearest checkpoint") {
		t.Fatal("the replay UI must show which checkpoint and direction were used")
	}
}

func TestMinimalEditIsInstructionLevel(t *testing.T) {
	for _, tc := range []struct {
		before, after, kind string
	}{
		{"abc", "abXc", "insert"},
		{"abXc", "abc", "delete"},
		{"abc", "aYc", "replace"},
		{"abc", "abc", "none"},
	} {
		if got := minimalEdit(tc.before, tc.after); got.Kind != tc.kind {
			t.Errorf("minimalEdit(%q,%q).Kind = %q, want %q", tc.before, tc.after, got.Kind, tc.kind)
		}
	}
	cmd := minimalEdit("hello", "hello world")
	if cmd.Kind != "insert" || cmd.At != 5 || cmd.New != " world" {
		t.Fatalf("typing must compress to one insert at the caret, got %+v", cmd)
	}
}

func TestAutoInputRecordsAndUndoReplays(t *testing.T) {
	ts, server := testHTTPServer(t)
	original := server.Journal.Projected()["a.md"]
	edited := "alpha line one\nalpha line two\nTYPED\n"

	status, trace := postForm(t, ts, "/ui/edit/input", url.Values{
		"path": {"a.md"}, "body": {edited},
	})
	if status != http.StatusOK || !strings.Contains(trace, "Instruction trace") {
		t.Fatalf("auto input must swap the trace fragment, got %d / %q", status, trace[:min(len(trace), 120)])
	}
	frames := server.Journal.Snapshots()
	last := frames[len(frames)-1]
	if last.Origin != "edit" || !strings.Contains(last.Instruction, "insert@") {
		t.Fatalf("each edit must be one minimal instruction, got %+v", last)
	}
	if server.Journal.Projected()["a.md"] == original {
		t.Fatal("the world must have moved")
	}

	// Undo replays one backward delta; that undo is itself recorded, so a
	// second undo is a redo (rollback.py 纪律 3：撤回撤销天然可用).
	postFormNoRedirect(t, ts, "/ui/edit/undo", url.Values{"path": {"a.md"}})
	if got := server.Journal.Projected()["a.md"]; got != original {
		t.Fatalf("undo must restore the exact prior blob, got %q want %q", got, original)
	}
	undoFrame := server.Journal.Snapshots()[len(server.Journal.Snapshots())-1]
	if undoFrame.Origin != "undo" || len(undoFrame.Forward) != 1 || len(undoFrame.Backward) != 1 {
		t.Fatalf("the undo itself must enter both columns, got %+v", undoFrame)
	}

	postFormNoRedirect(t, ts, "/ui/edit/undo", url.Values{"path": {"a.md"}})
	if got := server.Journal.Projected()["a.md"]; got == original {
		t.Fatal("a second undo (redo of the undo) must restore the edit")
	}
}
