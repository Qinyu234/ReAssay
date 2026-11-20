package fsman

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"reassay/world"
)

func newManager(t *testing.T, files map[string]string) (*Manager, *world.World, *world.Chain) {
	t.Helper()
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatalf("open world: %v", err)
	}
	for name, content := range files {
		if err := w.WriteBytes(name, []byte(content)); err != nil {
			t.Fatalf("seed %s: %v", name, err)
		}
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		t.Fatalf("open chain: %v", err)
	}
	manager, err := New(w, chain)
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	return manager, w, chain
}

func runScript(t *testing.T, m *Manager, script string) Reply {
	t.Helper()
	reply := m.Run(context.Background(), script)
	if reply.Err != nil {
		t.Fatalf("run %q: %v", script, reply.Err)
	}
	return reply
}

func TestAndStopsOnFailure(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	reply := manager.Run(context.Background(), "cat missing.txt && echo reached > out.txt")
	if reply.Exit == 0 {
		t.Fatal("&& continued past a failure")
	}
	if exists, _ := w.ExistsFile("out.txt"); exists {
		t.Fatal("the second stage ran despite the failure")
	}
	if len(reply.Atoms) != 2 || !reply.Atoms[1].Skipped {
		t.Fatalf("atoms = %+v", reply.Atoms)
	}
}

func TestOrRunsOnFailureAndSkipsOnSuccess(t *testing.T) {
	manager, w, _ := newManager(t, map[string]string{"a.txt": "x\n"})
	reply := manager.Run(context.Background(), "cat missing.txt || echo fallback > out.txt")
	if reply.Exit != 0 {
		t.Fatalf("exit = %d, err = %v", reply.Exit, reply.Err)
	}
	if content, _ := w.Read("out.txt"); content != "fallback\n" {
		t.Fatalf("out.txt = %q", content)
	}

	reply = runScript(t, manager, "cat a.txt || echo nope > second.txt")
	if len(reply.Atoms) != 2 || !reply.Atoms[1].Skipped {
		t.Fatalf("atoms = %+v", reply.Atoms)
	}
	if exists, _ := w.ExistsFile("second.txt"); exists {
		t.Fatal("|| ran after a success")
	}
}

func TestSemicolonAlwaysContinues(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	manager.Run(context.Background(), "cat missing.txt ; echo reached > out.txt")
	if exists, _ := w.ExistsFile("out.txt"); !exists {
		t.Fatal("; stopped after a failure")
	}
}

func TestAtomsShareGroupAndStage(t *testing.T) {
	manager, _, chain := newManager(t, nil)
	reply := runScript(t, manager, "echo a > a.txt && echo b > b.txt")
	if reply.Group == "" {
		t.Fatal("no group")
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("records = %d", len(records))
	}
	for index, record := range records {
		if record.Group != reply.Group {
			t.Errorf("record %d group = %q, want %q", record.Seq, record.Group, reply.Group)
		}
		if record.Stage != index+1 {
			t.Errorf("record %d stage = %d", record.Seq, record.Stage)
		}
	}
}

func TestCdMakesPathsRelativeAndUndoUsesRoot(t *testing.T) {
	manager, w, chain := newManager(t, nil)
	reply := runScript(t, manager, "mkdir -p sub && cd sub && echo x > f.txt")
	if content, err := w.Read("sub/f.txt"); err != nil || content != "x\n" {
		t.Fatalf("sub/f.txt = %q, %v", content, err)
	}
	if reply.Cwd != "sub" {
		t.Fatalf("cwd = %q", reply.Cwd)
	}
	// 视角是调用级的：下一次调用又从根开始，所以要再 cd 一次。
	if got := runScript(t, manager, "cd sub && pwd").Output; !strings.HasSuffix(strings.TrimSpace(got), "sub") {
		t.Fatalf("pwd = %q", got)
	}
	if got := strings.TrimSpace(runScript(t, manager, "pwd").Output); got != manager.World().Root() {
		t.Fatalf("pwd without cd = %q, want %q", got, manager.World().Root())
	}
	// 撤销不关心 cd 过哪里：链里的路径是根相对的。
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo redirect: %v", err)
	}
	if exists, _ := w.ExistsFile("sub/f.txt"); exists {
		t.Fatal("undo did not remove sub/f.txt")
	}
}

func TestCdOutsideWorldIsRefused(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	reply := runScript(t, manager, "cd ..")
	if reply.Cwd != "" {
		t.Fatalf("cd .. at root should stay at root, cwd = %q", reply.Cwd)
	}
	if reply = manager.Run(context.Background(), "cd nope"); reply.Err == nil {
		t.Fatal("cd to a missing directory was accepted")
	}
}

func TestReadsSeeEarlierWritesInTheSameCall(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	reply := runScript(t, manager, "echo one > a.txt && cat a.txt")
	if reply.Output != "one\n" {
		t.Fatalf("output = %q", reply.Output)
	}
	if len(reply.Atoms) != 2 || reply.Atoms[1].Seq != 0 {
		t.Fatalf("read atom should not be recorded: %+v", reply.Atoms)
	}
}

func TestParseErrorLeavesWorldUntouched(t *testing.T) {
	manager, w, chain := newManager(t, nil)
	reply := manager.Run(context.Background(), "echo a > a.txt\nfrobnicate x")
	if reply.Err == nil {
		t.Fatal("bad script accepted")
	}
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("first line ran despite the veto")
	}
	records, _ := chain.Records()
	if len(records) != 0 {
		t.Fatalf("records = %d", len(records))
	}
}

// 写按提交顺序落地：链的顺序就是提交顺序，没有两条记录抢同一个号。
func TestConcurrentWritesAreTotallyOrdered(t *testing.T) {
	manager, w, chain := newManager(t, nil)
	const writers = 8
	var group sync.WaitGroup
	group.Add(writers)
	for index := 0; index < writers; index++ {
		go func(index int) {
			defer group.Done()
			reply := manager.Run(context.Background(), fmt.Sprintf("echo %d > f%d.txt", index, index))
			if reply.Err != nil {
				t.Errorf("writer %d: %v", index, reply.Err)
			}
		}(index)
	}
	group.Wait()

	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != writers {
		t.Fatalf("records = %d, want %d", len(records), writers)
	}
	seen := make(map[int64]bool)
	for _, record := range records {
		if seen[record.Seq] {
			t.Fatalf("duplicate seq %d", record.Seq)
		}
		seen[record.Seq] = true
	}
	for index := 0; index < writers; index++ {
		path := fmt.Sprintf("f%d.txt", index)
		if content, err := w.Read(path); err != nil || content != fmt.Sprintf("%d\n", index) {
			t.Fatalf("%s = %q, %v", path, content, err)
		}
	}
}

func TestChainRecordsTheSegmentNotTheWholeLine(t *testing.T) {
	manager, _, chain := newManager(t, nil)
	runScript(t, manager, "echo a > a.txt && echo b > b.txt")
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"echo a > a.txt", "echo b > b.txt"}
	if len(records) != len(want) {
		t.Fatalf("records = %d", len(records))
	}
	for index, record := range records {
		if record.Cmd != want[index] {
			t.Errorf("record %d cmd = %q, want %q", record.Seq, record.Cmd, want[index])
		}
	}
}

// 读可以并行，而且读到的不是半张世界：每个读者都看得见提交在它之前的全部写。
func TestConcurrentReadsSeeAllPriorWrites(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	for index := 0; index < 4; index++ {
		runScript(t, manager, fmt.Sprintf("echo %d > f%d.txt", index, index))
	}
	var group sync.WaitGroup
	for reader := 0; reader < 8; reader++ {
		group.Add(1)
		go func() {
			defer group.Done()
			reply := manager.Run(context.Background(), "ls")
			if reply.Err != nil {
				t.Errorf("ls: %v", reply.Err)
			}
			if got := strings.Fields(reply.Output); len(got) != 4 {
				t.Errorf("ls saw %d entries: %q", len(got), reply.Output)
			}
		}()
	}
	group.Wait()
}
