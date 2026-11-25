package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestWritesAreRecordedAndReversible(t *testing.T) {
	cases := []struct {
		name   string
		seed   map[string]string
		script string
		exit   int
		after  func(t *testing.T, root string)
	}{{name: "echo redirect creates a file", script: "echo hi > a.txt", exit: 0, after: func(t *testing.T, root string) {
		if _, err := os.Stat(filepath.Join(root, "a.txt")); err != nil {
			t.Fatalf("a.txt should exist: %v", err)
		}
	}}, {name: "mkdir -p creates directories", script: "mkdir -p d/e", exit: 0, after: func(t *testing.T, root string) {
		if _, err := os.Stat(filepath.Join(root, "d", "e")); err != nil {
			t.Fatalf("d/e should exist: %v", err)
		}
	}}, {name: "rm deletes a file", seed: map[string]string{"a.txt": "keep me\n"},
		script: "rm a.txt"}, {name: "mv renames",
		seed: map[string]string{"a.txt": "move me\n"}, script: "mv a.txt b.txt", after: func(t *testing.T, root string) {
			if _, err := os.Stat(filepath.Join(root, "a.txt")); err == nil {
				t.Fatal("a.txt should already have been moved away")
			}
			if _, err := os.Stat(filepath.Join(root, "b.txt")); err != nil {
				t.Fatalf("b.txt should exist: %v", err)
			}
		}}, {name: "sed -i edits in place", seed: map[string]string{"f.txt": "x\n"},
		script: "sed -i 's/x/y/' f.txt"}, {name: "tool write", seed: map[string]string{"t.txt": "old\n"}}}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			m, w, chain := newManager(t, tc.seed)
			before, err := w.Capture()
			if err != nil {
				t.Fatal(err)
			}
			var exit int
			switch tc.name {
			case "tool write":
				reply := m.Write(context.Background(), "t.txt", "new\n", "call-1")
				if reply.Err != nil {
					t.Fatalf("write: %v", reply.Err)
				}
				exit = reply.Exit
			default:
				reply := m.Run(context.Background(), tc.script, "call-1")
				if reply.Err != nil {
					t.Fatalf("run %q: %v", tc.script, reply.Err)
				}
				exit = reply.Exit
			}
			if exit != tc.exit {
				t.Fatalf("exit code %d, want %d", exit, tc.exit)
			}
			records, err := chain.Records()
			if err != nil {
				t.Fatal(err)
			}
			if len(records) != 1 {
				t.Fatalf("expected exactly 1 record, got %d", len(records))
			}
			if records[0].Call != "call-1" {
				t.Errorf("recorded call = %q, want call-1", records[0].Call)
			}
			if len(records[0].Pairs) == 0 {
				t.Fatal("record has no instruction pairs")
			}
			if tc.after != nil {
				tc.after(t, w.Root())
			}
			undoAll(t, w, chain, before)
			if tc.name == "mkdir -p creates directories" {
				if _, err := os.Stat(filepath.Join(w.Root(), "d")); err == nil {
					t.Fatal("d still exists after undo: the inverse did not remove the directory")
				}
			}
		})
	}
}
