package filesystem

import (
	"context"
	"strings"
	"testing"
)

func TestWriteCreatesAndUndoRemoves(t *testing.T) {
	manager, w, chain := newManager(t, nil)
	reply := manager.Write(context.Background(), "a.txt", "hello", "")
	if reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	if reply.Output != "wrote 5 bytes to a.txt" {
		t.Fatalf("output = %q", reply.Output)
	}
	if reply.Seq != 1 || reply.Group == "" || len(reply.Atoms) != 1 {
		t.Fatalf("chain pointer was not filled: seq=%d group=%q atoms=%+v", reply.Seq, reply.Group, reply.Atoms)
	}
	if content, err := w.Read("a.txt"); err != nil || content != "hello" {
		t.Fatalf("content = %q, %v", content, err)
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || len(records[0].Pairs) != 1 || records[0].Pairs[0].Forward.Kind != "fs.redirect" {
		t.Fatalf("record is wrong: %+v", records)
	}

	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("the newly created file should disappear after undo")
	}
}

func TestWriteOverwritesAndUndoRestores(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "old"})
	reply := manager.Write(context.Background(), "a.txt", "new", "")
	if reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	if content, _ := w.Read("a.txt"); content != "new" {
		t.Fatalf("content = %q", content)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if content, _ := w.Read("a.txt"); content != "old" {
		t.Fatalf("content after undo = %q", content)
	}
}

func TestWriteCreatesParents(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	if reply := manager.Write(context.Background(), "a/b/c.txt", "x", ""); reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	if content, err := w.Read("a/b/c.txt"); err != nil || content != "x" {
		t.Fatalf("content = %q, %v", content, err)
	}
}

func TestEditReplacesUniqueTextAndUndoRestores(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "one two one"})
	reply := manager.Edit(context.Background(), "a.txt", "two", "TWO", "")
	if reply.Err != nil {
		t.Fatalf("edit: %v", reply.Err)
	}
	if reply.Output != "edited a.txt" {
		t.Fatalf("output = %q", reply.Output)
	}
	if content, _ := w.Read("a.txt"); content != "one TWO one" {
		t.Fatalf("content = %q", content)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if content, _ := w.Read("a.txt"); content != "one two one" {
		t.Fatalf("content after undo = %q", content)
	}
}

func TestEditRefusesMissingText(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "abc"})
	reply := manager.Edit(context.Background(), "a.txt", "zzz", "x", "")
	if reply.Err == nil || reply.Err.Error() != "edit: old text not found in a.txt" {
		t.Fatalf("err = %v", reply.Err)
	}
	if reply.Exit != 1 {
		t.Fatalf("exit = %d", reply.Exit)
	}
	if content, _ := w.Read("a.txt"); content != "abc" {
		t.Fatalf("content was modified: %q", content)
	}
	if records, _ := chain.Records(); len(records) != 0 {
		t.Fatalf("must not enter the chain: %d records", len(records))
	}
}

func TestEditRefusesDuplicateText(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "x x"})
	reply := manager.Edit(context.Background(), "a.txt", "x", "y", "")
	if reply.Err == nil || reply.Err.Error() != "edit: old text occurs 2 times in a.txt; make it unique" {
		t.Fatalf("err = %v", reply.Err)
	}
	if content, _ := w.Read("a.txt"); content != "x x" {
		t.Fatalf("content was modified: %q", content)
	}
	if records, _ := chain.Records(); len(records) != 0 {
		t.Fatalf("must not enter the chain: %d records", len(records))
	}
}

func TestEditRefusesEmptyOld(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "abc"})
	reply := manager.Edit(context.Background(), "a.txt", "", "x", "")
	if reply.Err == nil || reply.Err.Error() != "edit: old is empty" {
		t.Fatalf("err = %v", reply.Err)
	}
}

func TestReadNumbersLinesAndDoesNotRecord(t *testing.T) {
	manager, _, chain := newManager(t, map[string]string{"a.txt": "one\ntwo\n"})
	reply := manager.Read("a.txt", 0, 0)
	if reply.Err != nil {
		t.Fatalf("read: %v", reply.Err)
	}
	if reply.Output != "1\tone\n2\ttwo\n" {
		t.Fatalf("output = %q", reply.Output)
	}
	if reply.Seq != 0 || reply.Group != "" || len(reply.Atoms) != 0 {
		t.Fatalf("read must not have a chain pointer: %+v", reply)
	}
	if records, _ := chain.Records(); len(records) != 0 {
		t.Fatalf("read entered the chain: %d records", len(records))
	}
}

func TestReadOffsetLimitAndTruncationNote(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "a\nb\nc\nd\ne\n"})
	if got := manager.Read("a.txt", 3, 2).Output; got != "3\tc\n4\td\n… (5 lines total; from line 3 only 2 lines shown)\n" {
		t.Fatalf("output = %q", got)
	}
	if got := manager.Read("a.txt", 1, 10).Output; strings.Contains(got, "… (") {
		t.Fatalf("wrote a note despite no truncation: %q", got)
	}
}

func TestReadReportsError(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	reply := manager.Read("missing.txt", 1, 2000)
	if reply.Err == nil || !strings.HasPrefix(reply.Err.Error(), "read: missing.txt: ") {
		t.Fatalf("err = %v", reply.Err)
	}
	if reply.Exit != 1 {
		t.Fatalf("exit = %d", reply.Exit)
	}
}
