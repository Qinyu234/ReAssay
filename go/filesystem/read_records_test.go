package filesystem

import (
	"context"
	"testing"

	"reassay/world"
)

func chainLen(t *testing.T, chain *world.Chain) int {
	t.Helper()
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	return len(records)
}

func TestReadToolRecordsOneRead(t *testing.T) {
	manager, _, chain := newManager(t, map[string]string{"a.txt": "one\ntwo\n"})
	before := chainLen(t, chain)

	reply := manager.Read("a.txt", 0, 0)
	if reply.Err != nil {
		t.Fatalf("read: %v", reply.Err)
	}
	if len(reply.Reads) != 1 {
		t.Fatalf("reads = %+v, want exactly one", reply.Reads)
	}
	read := reply.Reads[0]
	if read.Path != "a.txt" || read.Digest != world.DigestOf([]byte("one\ntwo\n")) {
		t.Fatalf("read = %+v", read)
	}
	if read.Lines != 2 || read.Bytes != 8 || read.Offset != 1 || read.Limit != readDefaultLimit {
		t.Fatalf("counts are wrong: %+v", read)
	}
	if read.Via != "read" || read.Call != "" || read.Dir {
		t.Fatalf("source is wrong: %+v", read)
	}
	if got := chainLen(t, chain); got != before {
		t.Fatalf("read entered the chain: %d -> %d", before, got)
	}
}

func TestBashCatRecordsRead(t *testing.T) {
	manager, _, chain := newManager(t, map[string]string{"a.txt": "hello\n"})
	before := chainLen(t, chain)

	reply := manager.Run(context.Background(), "cat a.txt", "call-cat")
	if reply.Err != nil {
		t.Fatalf("cat: %v", reply.Err)
	}
	if len(reply.Reads) != 1 {
		t.Fatalf("reads = %+v", reply.Reads)
	}
	read := reply.Reads[0]
	if read.Path != "a.txt" || read.Via != "bash:cat" || read.Call != "call-cat" {
		t.Fatalf("read = %+v", read)
	}
	if read.Digest != world.DigestOf([]byte("hello\n")) || read.Dir {
		t.Fatalf("digest is wrong: %+v", read)
	}
	if got := chainLen(t, chain); got != before {
		t.Fatalf("read entered the chain: %d -> %d", before, got)
	}
}

func TestBashGrepRecordsFileNotPattern(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "foo\nbar\n"})
	reply := manager.Run(context.Background(), "grep -n foo a.txt", "call-grep")
	if reply.Err != nil {
		t.Fatalf("grep: %v", reply.Err)
	}
	if len(reply.Reads) != 1 {
		t.Fatalf("reads = %+v", reply.Reads)
	}
	if reply.Reads[0].Path != "a.txt" || reply.Reads[0].Via != "bash:grep" {
		t.Fatalf("read = %+v", reply.Reads[0])
	}
}

func TestBashCatMissingRecordsNothing(t *testing.T) {
	manager, _, chain := newManager(t, nil)
	before := chainLen(t, chain)
	reply := manager.Run(context.Background(), "cat missing.txt", "")
	if reply.Exit == 0 || reply.Err == nil {
		t.Fatalf("cat missing should fail: exit=%d err=%v", reply.Exit, reply.Err)
	}
	if len(reply.Reads) != 0 {
		t.Fatalf("a missing path was recorded as a read: %+v", reply.Reads)
	}
	if got := chainLen(t, chain); got != before {
		t.Fatalf("chain changed: %d -> %d", before, got)
	}
}

func TestReadDigestChangesAfterWrite(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "old\n"})
	first := manager.Read("a.txt", 0, 0)
	if first.Err != nil || len(first.Reads) != 1 {
		t.Fatalf("first read: %+v", first)
	}
	if reply := manager.Write(context.Background(), "a.txt", "new\n", "call-write"); reply.Err != nil {
		t.Fatalf("write: %v", reply.Err)
	}
	second := manager.Read("a.txt", 0, 0)
	if second.Err != nil || len(second.Reads) != 1 {
		t.Fatalf("second read: %+v", second)
	}
	if first.Reads[0].Digest == second.Reads[0].Digest {
		t.Fatalf("digest did not change after the write: %s", first.Reads[0].Digest)
	}
	if second.Reads[0].Digest != world.DigestOf([]byte("new\n")) {
		t.Fatalf("digest is not the new content: %s", second.Reads[0].Digest)
	}
}

func TestBashLsRecordsDirRead(t *testing.T) {
	manager, _, chain := newManager(t, map[string]string{"d/a.txt": "x\n"})
	before := chainLen(t, chain)
	reply := manager.Run(context.Background(), "ls d", "")
	if reply.Err != nil {
		t.Fatalf("ls: %v", reply.Err)
	}
	if len(reply.Reads) != 1 {
		t.Fatalf("reads = %+v", reply.Reads)
	}
	read := reply.Reads[0]
	if read.Path != "d" || !read.Dir || read.Digest != "" || read.Via != "bash:ls" {
		t.Fatalf("read = %+v", read)
	}
	if got := chainLen(t, chain); got != before {
		t.Fatalf("read entered the chain: %d -> %d", before, got)
	}
}
