package filesystem

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"reassay/hlc"
	"reassay/world"
)

func undoAll(t *testing.T, w *world.World, chain *world.Chain, seed *world.Snapshot) {
	t.Helper()
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) == 0 {
		t.Fatal("no records to undo")
	}
	if _, err := chain.UndoN(w, len(records)); err != nil {
		t.Fatalf("undo: %v", err)
	}
	got, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}
	if len(got.Files) != len(seed.Files) {
		t.Fatalf("after undo there are %d files, seed had %d", len(got.Files), len(seed.Files))
	}
	for path, digest := range seed.Files {
		if got.Files[path] != digest {
			t.Fatalf("digest of %s changed after undo", path)
		}
	}
}

func TestRunAtomDoesNotAppendWhenClockSaveFails(t *testing.T) {
	m, w, chain := newManager(t, nil)
	clockPath := filepath.Join(w.State(), "clock.json")
	clock, err := hlc.New("test", clockPath)
	if err != nil {
		t.Fatal(err)
	}
	m.Clock = clock
	if err := os.Remove(clockPath); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.Mkdir(clockPath, 0o755); err != nil {
		t.Fatal(err)
	}

	reply := m.Run(context.Background(), "echo hi > a.txt", "call-clock")
	if reply.Err == nil || !strings.Contains(reply.Err.Error(), "clock") {
		t.Fatalf("continued even though the clock could not be saved: %+v", reply)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("still wrote %d records after the clock failure", len(records))
	}
	if _, err := os.Stat(filepath.Join(w.Root(), "a.txt")); !os.IsNotExist(err) {
		t.Fatalf("a.txt still exists after the clock failure: %v", err)
	}
	if _, pending, err := chain.Interrupted(); err != nil {
		t.Fatal(err)
	} else if pending {
		t.Fatal("pending.json remained after the clock failure and rollback")
	}
}

func TestRunAtomRollsBackPartialFailure(t *testing.T) {
	m, w, chain := newManager(t, map[string]string{"f.txt": "a\n"})

	reply := m.Run(context.Background(), "sed -i -e 's/a/b/' -e 'bad' f.txt", "call-partial")
	if reply.Err == nil {
		t.Fatalf("the second sed script is invalid but the whole segment reported success: %+v", reply)
	}
	content, err := w.Read("f.txt")
	if err != nil {
		t.Fatal(err)
	}
	if content != "a\n" {
		t.Fatalf("after partial execution f.txt = %q, want rollback to %q", content, "a\n")
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("still wrote %d records after a partial-execution failure", len(records))
	}
	if _, pending, err := chain.Interrupted(); err != nil {
		t.Fatal(err)
	} else if pending {
		t.Fatal("pending.json remained after the partial-execution rollback")
	}
}

func TestRunAtomRollsBackWhenAppendFails(t *testing.T) {
	m, w, chain := newManager(t, nil)
	if err := os.WriteFile(chain.Path(), []byte("not a record\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	reply := m.Run(context.Background(), "echo hi > a.txt", "call-rollback")
	if reply.Err == nil {
		t.Fatalf("the chain was corrupt but it reported success: %+v", reply)
	}
	if !strings.Contains(reply.Err.Error(), "rolled back") {
		t.Fatalf("error does not mention rollback: %v", reply.Err)
	}
	if _, err := os.Stat(filepath.Join(w.Root(), "a.txt")); !os.IsNotExist(err) {
		t.Fatalf("a.txt still exists after the append failure (changed but unrecorded): %v", err)
	}
	if _, pending, err := chain.Interrupted(); err != nil {
		t.Fatal(err)
	} else if pending {
		t.Fatal("pending.json remained after a successful rollback")
	}
}

func TestWritesAreRecordedAndReversible(t *testing.T) {
	cases := []struct {
		name   string
		seed   map[string]string
		script string
		exit   int
		after  func(t *testing.T, root string)
	}{
		{
			name: "echo redirect creates a file", script: "echo hi > a.txt", exit: 0,
			after: func(t *testing.T, root string) {
				if _, err := os.Stat(filepath.Join(root, "a.txt")); err != nil {
					t.Fatalf("a.txt should exist: %v", err)
				}
			},
		},
		{
			name: "mkdir -p creates directories", script: "mkdir -p d/e", exit: 0,
			after: func(t *testing.T, root string) {
				if _, err := os.Stat(filepath.Join(root, "d", "e")); err != nil {
					t.Fatalf("d/e should exist: %v", err)
				}
			},
		},
		{
			name: "rm deletes a file", seed: map[string]string{"a.txt": "keep me\n"}, script: "rm a.txt",
		},
		{
			name: "mv renames", seed: map[string]string{"a.txt": "move me\n"}, script: "mv a.txt b.txt",
			after: func(t *testing.T, root string) {
				if _, err := os.Stat(filepath.Join(root, "a.txt")); err == nil {
					t.Fatal("a.txt should already have been moved away")
				}
				if _, err := os.Stat(filepath.Join(root, "b.txt")); err != nil {
					t.Fatalf("b.txt should exist: %v", err)
				}
			},
		},
		{
			name: "sed -i edits in place", seed: map[string]string{"f.txt": "x\n"}, script: "sed -i 's/x/y/' f.txt",
		},
		{
			name: "tool write", seed: map[string]string{"t.txt": "old\n"},
		},
	}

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

func TestReadsLeaveNoRecord(t *testing.T) {
	m, w, chain := newManager(t, map[string]string{"a.txt": "hello\n"})
	for _, script := range []string{"cat a.txt", "grep -n hello a.txt", "ls", "go version"} {
		reply := m.Run(context.Background(), script, "")
		if reply.Err != nil {
			t.Fatalf("%q: %v", script, reply.Err)
		}
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("read-only operations left %d records", len(records))
	}
	_ = w
}

func TestExternalProgramWritesAreRecorded(t *testing.T) {
	unformatted := "package p\nfunc F( ){\nreturn\n}\n"
	m, w, chain := newManager(t, map[string]string{"p.go": unformatted})
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}

	reply := m.Run(context.Background(), "gofmt -w p.go", "call-fmt")
	if reply.Err != nil {
		t.Fatalf("gofmt: %v", reply.Err)
	}
	if reply.Exit != 0 {
		t.Fatalf("gofmt exit code %d: %s", reply.Exit, reply.Output)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("gofmt changed files but there are %d records", len(records))
	}

	undoAll(t, w, chain, before)
	raw, err := os.ReadFile(filepath.Join(w.Root(), "p.go"))
	if err != nil {
		t.Fatal(err)
	}
	if string(raw) != unformatted {
		t.Fatalf("bytes differ after undo: %q", raw)
	}
}

func TestExternalProgramFailureStillRecords(t *testing.T) {
	script := `package main

import (
	"fmt"
	"os"
)

func main() {
	os.WriteFile("out.txt", []byte("half"), 0o644)
	fmt.Println("wrote out.txt")
	os.Exit(3)
}
`
	m, w, chain := newManager(t, map[string]string{"fail.go": script})
	before, err := w.Capture()
	if err != nil {
		t.Fatal(err)
	}

	reply := m.Run(context.Background(), "go run fail.go", "call-go")
	if reply.Err != nil {
		t.Fatalf("run go: %v", reply.Err)
	}
	if reply.Exit == 0 {
		t.Fatalf("should exit non-zero: %s", reply.Output)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 {
		t.Fatalf("the external program wrote files and then failed; there should still be 1 record, got %d", len(records))
	}
	if _, err := os.Stat(filepath.Join(w.Root(), "out.txt")); err != nil {
		t.Fatalf("out.txt should exist: %v", err)
	}

	undoAll(t, w, chain, before)
	if _, err := os.Stat(filepath.Join(w.Root(), "out.txt")); err == nil {
		t.Fatal("out.txt still exists after undo")
	}
}

func TestRefusedWriteLeavesNoRecord(t *testing.T) {
	m, _, chain := newManager(t, nil)
	reply := m.Run(context.Background(), "echo secret > .hidden", "call-dot")
	if reply.Err == nil && reply.Exit == 0 {
		t.Fatal("paths starting with a dot should be rejected")
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("the denied write left %d records", len(records))
	}
}
