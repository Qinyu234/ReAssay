package filesystem

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"testing"

	"reassay/bash"
	"reassay/world"
)

// testMount 是测试里统一的挂载点。每个 manager 都必须挂载：没有「未挂载」
// 兼容模式。
func testMount() bash.Mount {
	return bash.Mount{Owner: "alice", Project: "proj"}
}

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
	manager, err := New(w, chain, testMount())
	if err != nil {
		t.Fatalf("new manager: %v", err)
	}
	return manager, w, chain
}

func runScript(t *testing.T, m *Manager, script string) Reply {
	t.Helper()
	reply := m.Run(context.Background(), script, "")
	if reply.Err != nil {
		t.Fatalf("run %q: %v", script, reply.Err)
	}
	return reply
}

func TestNewRejectsMissingOrInvalidMount(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	cases := []bash.Mount{
		{},                              // 零值：没有人「不挂载」
		{Owner: "alice"},                // 缺 project
		{Project: "proj"},               // 缺 owner
		{Owner: "alice", Project: ".."}, // ..
		{Owner: "a/b", Project: "proj"}, // 路径分隔符
	}
	for _, mount := range cases {
		manager, err := New(w, chain, mount)
		if err == nil {
			t.Errorf("mount %+v was accepted", mount)
			continue
		}
		if manager != nil {
			t.Errorf("mount %+v returned a manager alongside the error", mount)
		}
		for _, word := range []string{"owner", "project"} {
			if !strings.Contains(err.Error(), word) {
				t.Errorf("mount %+v error = %v, want it to mention %q", mount, err, word)
			}
		}
	}
}

// pwd 是虚拟坐标，输出里不能出现宿主绝对路径的任何片段。
func TestPwdIsVirtualAndDoesNotLeakHostRoot(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	reply := runScript(t, manager, "pwd")
	if want := testMount().Path() + "\n"; reply.Output != want {
		t.Fatalf("pwd = %q, want %q", reply.Output, want)
	}
	if reply.Cwd != testMount().Path() {
		t.Fatalf("cwd = %q, want %q", reply.Cwd, testMount().Path())
	}
	if strings.Contains(reply.Output, w.Root()) {
		t.Fatalf("pwd leaked the host root %q: %q", w.Root(), reply.Output)
	}
	// 错误消息同样不能带宿主路径。
	if failed := manager.Run(context.Background(), "cat nope.txt", ""); failed.Err == nil {
		t.Fatal("cat of a missing file succeeded")
	} else if strings.Contains(failed.Err.Error(), w.Root()) {
		t.Fatalf("error leaked the host root: %v", failed.Err)
	}
}

// 从挂载点 cd .. 到账户层，ls 只出项目名——兄弟项目和宿主目录都不该出现。
func TestAccountLayerListsOnlyTheProject(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	reply := runScript(t, manager, "cd .. && ls")
	if reply.Cwd != "/alice" {
		t.Fatalf("cwd = %q, want /alice", reply.Cwd)
	}
	if reply.Output != "proj/\n" {
		t.Fatalf("ls at the account layer = %q, want %q", reply.Output, "proj/\n")
	}
}

func TestAndStopsOnFailure(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	reply := manager.Run(context.Background(), "cat missing.txt && echo reached > out.txt", "")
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
	reply := manager.Run(context.Background(), "cat missing.txt || echo fallback > out.txt", "")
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
	manager.Run(context.Background(), "cat missing.txt ; echo reached > out.txt", "")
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
	if reply.Cwd != "/alice/proj/sub" {
		t.Fatalf("cwd = %q, want /alice/proj/sub", reply.Cwd)
	}
	// 视角是调用级的：下一次调用又从挂载点开始，所以要再 cd 一次。
	if got := runScript(t, manager, "cd sub && pwd").Output; got != "/alice/proj/sub\n" {
		t.Fatalf("pwd = %q", got)
	}
	if got := runScript(t, manager, "pwd").Output; got != "/alice/proj\n" {
		t.Fatalf("pwd without cd = %q, want /alice/proj", got)
	}
	// 撤销不关心 cd 过哪里：链里的路径是根相对的。
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo redirect: %v", err)
	}
	if exists, _ := w.ExistsFile("sub/f.txt"); exists {
		t.Fatal("undo did not remove sub/f.txt")
	}
}

func TestCdClampsAtVirtualRootAndRefusesOutside(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	// 挂载点的 .. 是账户层，不是宿主目录。
	reply := runScript(t, manager, "cd ..")
	if reply.Cwd != "/alice" {
		t.Fatalf("cd .. at the mount point should reach /alice, cwd = %q", reply.Cwd)
	}
	// 到虚拟根后再 .. 夹在 /。
	reply = runScript(t, manager, "cd / ; cd ..")
	if reply.Cwd != "/" {
		t.Fatalf("cd .. at the virtual root should stay at /, cwd = %q", reply.Cwd)
	}
	// 挂载点之外一律不存在。
	if reply = manager.Run(context.Background(), "cd /etc", ""); reply.Err == nil {
		t.Fatal("cd outside the mount was accepted")
	}
	if reply = manager.Run(context.Background(), "cd nope", ""); reply.Err == nil {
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
	reply := manager.Run(context.Background(), "echo a > a.txt\nfrobnicate x", "")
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
			reply := manager.Run(context.Background(), fmt.Sprintf("echo %d > f%d.txt", index, index), "")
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

// —— 以下是从 bash 挪过来的脚本级测试：执行顺序与记账归 FS manager ——

func readFile(t *testing.T, w *world.World, path string) string {
	t.Helper()
	content, err := w.Read(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return content
}

func TestEchoRedirect(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	runScript(t, manager, "echo hi > a.txt")
	if got := readFile(t, w, "a.txt"); got != "hi\n" {
		t.Fatalf("content = %q", got)
	}
	runScript(t, manager, "echo hi >> a.txt")
	if got := readFile(t, w, "a.txt"); got != "hi\nhi\n" {
		t.Fatalf("content = %q", got)
	}
}

func TestEchoNoNewline(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	runScript(t, manager, "echo -n hi > a.txt")
	if got := readFile(t, w, "a.txt"); got != "hi" {
		t.Fatalf("content = %q", got)
	}
}

func TestAppendToMissingFileFails(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	if reply := manager.Run(context.Background(), "echo hi >> a.txt", ""); reply.Err == nil {
		t.Fatal("append to a missing file succeeded")
	}
}

func TestTouchExistingFileIsNoop(t *testing.T) {
	manager, _, chain := newManager(t, map[string]string{"a.txt": "x\n"})
	runScript(t, manager, "touch a.txt")
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("touch on an existing file recorded %d rows", len(records))
	}
	runScript(t, manager, "touch b.txt")
	records, _ = chain.Records()
	if len(records) != 1 {
		t.Fatalf("touch on a missing file recorded %d rows", len(records))
	}
}

func TestCpOverwritesAndUndoRestores(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
	runScript(t, manager, "cp a.txt b.txt")
	if got := readFile(t, w, "b.txt"); got != "a\n" {
		t.Fatalf("content = %q", got)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if got := readFile(t, w, "b.txt"); got != "b\n" {
		t.Fatalf("after undo: %q", got)
	}
}

func TestMvRefusesExistingTarget(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "a\n", "b.txt": "b\n"})
	if reply := manager.Run(context.Background(), "mv a.txt b.txt", ""); reply.Err == nil {
		t.Fatal("mv onto an existing target succeeded")
	}
}

func TestRmMakesFileInvisible(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "a\n"})
	runScript(t, manager, "rm a.txt")
	if _, err := w.Read("a.txt"); err == nil {
		t.Fatal("rm left the file readable")
	}
	runScript(t, manager, "ls")
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if got := readFile(t, w, "a.txt"); got != "a\n" {
		t.Fatalf("after undo: %q", got)
	}
}

func TestMkdirParents(t *testing.T) {
	manager, w, chain := newManager(t, nil)
	runScript(t, manager, "mkdir -p a/b/c")
	for _, dir := range []string{"a", "a/b", "a/b/c"} {
		ok, err := w.IsDir(dir)
		if err != nil || !ok {
			t.Fatalf("%s is not a directory: %v %v", dir, ok, err)
		}
	}
	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 1 || len(records[0].Pairs) != 3 {
		t.Fatalf("mkdir -p recorded %d rows / %d pairs", len(records), len(records[0].Pairs))
	}
}

func TestSedSubstituteAndUndo(t *testing.T) {
	manager, w, chain := newManager(t, map[string]string{"a.txt": "one\ntwo\nthree\n"})
	runScript(t, manager, "sed -i s/two/TWO/ a.txt")
	if got := readFile(t, w, "a.txt"); got != "one\nTWO\nthree\n" {
		t.Fatalf("content = %q", got)
	}
	if _, err := chain.Undo(w); err != nil {
		t.Fatalf("undo: %v", err)
	}
	if got := readFile(t, w, "a.txt"); got != "one\ntwo\nthree\n" {
		t.Fatalf("after undo: %q", got)
	}
}

func TestSedAddresses(t *testing.T) {
	cases := []struct {
		script string
		want   string
	}{
		{"sed -i 2d a.txt", "a\nc\n"},
		{"sed -i 2c X a.txt", "a\nX\nc\n"},
		{"sed -i 2a N a.txt", "a\nb\nN\nc\n"},
		{"sed -i 1i N a.txt", "N\na\nb\nc\n"},
		{"sed -i 2,3c X a.txt", "a\nX\n"},
		{"sed -i 9d a.txt", "a\nb\nc\n"},
		{"sed -i 2s/b/B/ a.txt", "a\nB\nc\n"},
		{"sed -i 2,3s/b/B/g a.txt", "a\nB\nc\n"},
	}
	for _, c := range cases {
		manager, w, _ := newManager(t, map[string]string{"a.txt": "a\nb\nc\n"})
		runScript(t, manager, c.script)
		if got := readFile(t, w, "a.txt"); got != c.want {
			t.Errorf("%s = %q, want %q", c.script, got, c.want)
		}
	}
}

func TestSedKeepsMissingTrailingNewline(t *testing.T) {
	manager, w, _ := newManager(t, map[string]string{"a.txt": "a\nb"})
	runScript(t, manager, "sed -i s/a/A/ a.txt")
	if got := readFile(t, w, "a.txt"); got != "A\nb" {
		t.Fatalf("content = %q", got)
	}
}

func TestCatLsGrepHeadTailWc(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{
		"a.txt":   "one\ntwo\nthree\n",
		"d/b.txt": "two\n",
		"d/c.txt": "other\n",
	})
	if got := runScript(t, manager, "cat a.txt").Output; got != "one\ntwo\nthree\n" {
		t.Fatalf("cat = %q", got)
	}
	if got := runScript(t, manager, "ls").Output; got != "a.txt\nd/\n" {
		t.Fatalf("ls = %q", got)
	}
	if got := runScript(t, manager, "ls d").Output; got != "b.txt\nc.txt\n" {
		t.Fatalf("ls d = %q", got)
	}
	if got := runScript(t, manager, "grep -n two *.txt").Output; got != "a.txt:2:two\n" {
		t.Fatalf("grep = %q", got)
	}
	if got := runScript(t, manager, "head -n 1 a.txt").Output; got != "one\n" {
		t.Fatalf("head = %q", got)
	}
	if got := runScript(t, manager, "tail -n 1 a.txt").Output; got != "three\n" {
		t.Fatalf("tail = %q", got)
	}
	if got := runScript(t, manager, "wc -l a.txt").Output; got != "3\n" {
		t.Fatalf("wc -l = %q", got)
	}
	if got := runScript(t, manager, "wc a.txt").Output; got != "3 3 14\n" {
		t.Fatalf("wc = %q", got)
	}
}

func TestFindAndDiff(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{
		"a.txt":   "x\n",
		"d/b.txt": "y\n",
		"d/c.go":  "z\n",
	})
	if got := runScript(t, manager, "find d -name *.txt").Output; got != "d/b.txt\n" {
		t.Fatalf("find = %q", got)
	}
	if got := runScript(t, manager, "diff a.txt d/b.txt").Output; got != "1\t<x\t>y\n" {
		t.Fatalf("diff = %q", got)
	}
}

func TestPipes(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "b\na\nc\na\n"})
	if got := runScript(t, manager, "cat a.txt | sort").Output; got != "a\na\nb\nc\n" {
		t.Fatalf("sort = %q", got)
	}
	if got := runScript(t, manager, "cat a.txt | sort | uniq -c").Output; got != "2 a\n1 b\n1 c\n" {
		t.Fatalf("uniq -c = %q", got)
	}
	if got := runScript(t, manager, "cat a.txt | grep a | wc -l").Output; got != "2\n" {
		t.Fatalf("grep|wc = %q", got)
	}
}

func TestPipeIntoRedirect(t *testing.T) {
	manager, w, _ := newManager(t, map[string]string{"a.txt": "b\na\n"})
	runScript(t, manager, "cat a.txt | sort > sorted.txt")
	if got := readFile(t, w, "sorted.txt"); got != "a\nb\n" {
		t.Fatalf("content = %q", got)
	}
}

func TestRefusals(t *testing.T) {
	manager, _, _ := newManager(t, map[string]string{"a.txt": "x\n"})
	cases := map[string]string{
		"ls > out.txt":      "redirect needs a stdout command",
		"echo a && && b":    "&& needs a command before it",
		"echo a &&":         "&& needs a command after it",
		"cat a.txt | tee x": "tee is not implemented yet; write the stage output with a redirect instead",
	}
	for script, want := range cases {
		reply := manager.Run(context.Background(), script, "")
		if reply.Err == nil {
			t.Errorf("%q was accepted", script)
			continue
		}
		if !strings.Contains(reply.Err.Error(), want) {
			t.Errorf("%q error = %v, want %q", script, reply.Err, want)
		}
	}
	// 这几条以前是拒绝的，现在要么认、要么是执行期错误。
	accepted := map[string]string{
		"frobnicate x": "unknown intercepted command: frobnicate",
		"echo a > b c": "redirect needs one target after the command",
		"cd /tmp":      "no such directory",
	}
	for script, want := range accepted {
		reply := manager.Run(context.Background(), script, "")
		if reply.Err == nil {
			t.Errorf("%q was accepted", script)
			continue
		}
		if !strings.Contains(reply.Err.Error(), want) {
			t.Errorf("%q error = %v, want %q", script, reply.Err, want)
		}
	}
}

// 一段脚本里有一行认不出，就一条都不执行。
func TestWholeScriptVetoes(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	if reply := manager.Run(context.Background(), "echo a > a.txt\nls > b.txt", ""); reply.Err == nil {
		t.Fatal("script with an unsupported line ran")
	}
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("earlier line was applied despite the veto")
	}
}

func TestMultilineScript(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	if got := runScript(t, manager, "echo a > a.txt\necho b > b.txt\ncat a.txt b.txt").Output; got != "a\nb\n" {
		t.Fatalf("output = %q", got)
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
			reply := manager.Run(context.Background(), "ls", "")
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
