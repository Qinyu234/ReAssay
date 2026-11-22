package filesystem

// 组合语法的执行语义：`!` 只改 exit，`( )` 回退视角，`{ }` 泄漏视角，
// 逆元仍然只覆盖「实际执行过的原子」。

import (
	"context"
	"strings"
	"testing"
)

func TestNegationFlipsAndOrConditions(t *testing.T) {
	manager, w, _ := newManager(t, map[string]string{"a.txt": "x\n"})

	// ! 把失败变成成功：&& 继续，|| 跳过。
	reply := runScript(t, manager, "! cat missing.txt && echo reached > out.txt")
	if reply.Exit != 0 {
		t.Fatalf("exit = %d", reply.Exit)
	}
	if content, err := w.Read("out.txt"); err != nil || content != "reached\n" {
		t.Fatalf("out.txt = %q, %v", content, err)
	}

	reply = runScript(t, manager, "! cat missing.txt || echo skipped > skipped.txt")
	if reply.Exit != 0 {
		t.Fatalf("exit = %d", reply.Exit)
	}
	if exists, _ := w.ExistsFile("skipped.txt"); exists {
		t.Fatal("|| ran after a negated failure became success")
	}

	// ! 把成功变成失败：|| 继续，&& 跳过。
	reply = runScript(t, manager, "! cat a.txt || echo fallback > fallback.txt")
	if reply.Exit != 0 {
		t.Fatalf("exit = %d", reply.Exit)
	}
	if content, err := w.Read("fallback.txt"); err != nil || content != "fallback\n" {
		t.Fatalf("fallback.txt = %q, %v", content, err)
	}

	reply = runScript(t, manager, "! cat a.txt && echo after > after.txt")
	if reply.Exit == 0 {
		t.Fatal("negated success should fail the call")
	}
	if exists, _ := w.ExistsFile("after.txt"); exists {
		t.Fatal("&& ran after a negated success")
	}
}

func TestNegatedCompoundInvertsTheWholeGroup(t *testing.T) {
	manager, w, _ := newManager(t, nil)

	reply := manager.Run(context.Background(), "! ( cat missing.txt ) && echo yes > yes.txt", "")
	if reply.Exit != 0 {
		t.Fatalf("exit = %d, err = %v", reply.Exit, reply.Err)
	}
	if content, err := w.Read("yes.txt"); err != nil || content != "yes\n" {
		t.Fatalf("yes.txt = %q, %v", content, err)
	}

	reply = manager.Run(context.Background(), "! ( mkdir d ) && echo no > no.txt", "")
	if reply.Exit == 0 {
		t.Fatalf("negated succeed should fail the call, exit = %d", reply.Exit)
	}
	if exists, _ := w.ExistsFile("no.txt"); exists {
		t.Fatal("&& ran after a negated group succeeded")
	}
}

// ( cd sub ... ) 里的 cd 只活在这一组里。
func TestSubshellDoesNotLeakCwd(t *testing.T) {
	manager, w, _ := newManager(t, map[string]string{"sub/x.txt": "hi\n"})

	reply := runScript(t, manager, "mkdir -p sub && echo hi > sub/x.txt && ( cd sub && cat x.txt ) && pwd")
	if reply.Cwd != "/alice/proj" {
		t.Fatalf("cwd leaked out of the subshell: %q", reply.Cwd)
	}
	if !strings.Contains(reply.Output, "hi\n") {
		t.Fatalf("output = %q", reply.Output)
	}
	if !strings.HasSuffix(strings.TrimSpace(reply.Output), "/alice/proj") {
		t.Fatalf("pwd after the subshell = %q", reply.Output)
	}

	// 子 shell 里的写落在子目录，撤销仍然按根相对路径。
	runScript(t, manager, "( cd sub && echo done > y.txt )")
	if content, err := w.Read("sub/y.txt"); err != nil || content != "done\n" {
		t.Fatalf("sub/y.txt = %q, %v", content, err)
	}

	// 组里最后一条失败，视角也不能漏出去。
	reply = manager.Run(context.Background(), "( cd sub && cat missing.txt ) ; pwd", "")
	if reply.Cwd != "/alice/proj" {
		t.Fatalf("cwd after a failing subshell = %q", reply.Cwd)
	}
	if !strings.HasSuffix(strings.TrimSpace(reply.Output), "/alice/proj") {
		t.Fatalf("pwd = %q", reply.Output)
	}
}

// { cd sub; ...; } 的 cd 泄漏到组外。
func TestBraceGroupLeaksCwd(t *testing.T) {
	manager, w, _ := newManager(t, nil)

	reply := runScript(t, manager, "mkdir -p sub && { cd sub; echo hi > f.txt; } && pwd")
	if reply.Cwd != "/alice/proj/sub" {
		t.Fatalf("cwd = %q, want /alice/proj/sub", reply.Cwd)
	}
	if content, err := w.Read("sub/f.txt"); err != nil || content != "hi\n" {
		t.Fatalf("sub/f.txt = %q, %v", content, err)
	}
	if !strings.HasSuffix(strings.TrimSpace(reply.Output), "/alice/proj/sub") {
		t.Fatalf("pwd = %q", reply.Output)
	}

	// 花括号组里最后一条失败，cd 照样泄漏。
	reply = manager.Run(context.Background(), "mkdir -p d && { cd d; cat missing.txt; } ; pwd", "")
	if reply.Cwd != "/alice/proj/d" {
		t.Fatalf("cwd = %q, want /alice/proj/d", reply.Cwd)
	}
}

func TestNestedSubshellAndBrace(t *testing.T) {
	manager, w, _ := newManager(t, nil)

	reply := runScript(t, manager,
		"mkdir -p a/b && ( cd a && { cd b; echo deep > z.txt; } && pwd ) && pwd")
	if reply.Cwd != "/alice/proj" {
		t.Fatalf("cwd = %q, want /alice/proj", reply.Cwd)
	}
	if content, err := w.Read("a/b/z.txt"); err != nil || content != "deep\n" {
		t.Fatalf("a/b/z.txt = %q, %v", content, err)
	}
	lines := strings.Split(strings.TrimSpace(reply.Output), "\n")
	if len(lines) != 2 {
		t.Fatalf("output = %q", reply.Output)
	}
	if want := "/alice/proj/a/b"; lines[0] != want {
		t.Fatalf("inner pwd = %q, want %q", lines[0], want)
	}
	if lines[1] != "/alice/proj" {
		t.Fatalf("outer pwd = %q, want %q", lines[1], "/alice/proj")
	}

	// { ( a ); }：子 shell 的视角回退后，花括号组看到的仍是挂载点。
	reply = runScript(t, manager, "mkdir -p a && { ( cd a ); } ; pwd")
	if reply.Cwd != "/alice/proj" {
		t.Fatalf("cwd = %q, want /alice/proj", reply.Cwd)
	}
}

// 整组被 && 跳过时，结束标记必须透明：不能把失败翻成成功。
func TestSkippedGroupMarkerIsTransparent(t *testing.T) {
	manager, w, _ := newManager(t, nil)
	reply := manager.Run(context.Background(),
		"cat missing.txt && ( echo x > a.txt ) || echo fallback > b.txt", "")
	if reply.Exit != 0 {
		t.Fatalf("exit = %d, err = %v", reply.Exit, reply.Err)
	}
	if exists, _ := w.ExistsFile("a.txt"); exists {
		t.Fatal("the skipped group ran")
	}
	if content, err := w.Read("b.txt"); err != nil || content != "fallback\n" {
		t.Fatalf("b.txt = %q, %v", content, err)
	}
}

// 子 shell 里的两次写各自入链，共享 group；undo -g 两条一起撤。
func TestUndoGroupRevertsEveryAtomInSubshell(t *testing.T) {
	manager, w, chain := newManager(t, nil)
	reply := runScript(t, manager, "( echo a > x.txt; echo b > y.txt )")

	records, err := chain.Records()
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 {
		t.Fatalf("records = %d, want 2", len(records))
	}
	for _, record := range records {
		if record.Group != reply.Group {
			t.Errorf("record %d group = %q, want %q", record.Seq, record.Group, reply.Group)
		}
		if record.Stage < 1 {
			t.Errorf("record %d has no stage", record.Seq)
		}
	}
	if records[0].Stage == records[1].Stage {
		t.Errorf("both records share stage %d", records[0].Stage)
	}

	count, err := chain.UndoGroup(w, reply.Group)
	if err != nil {
		t.Fatalf("undo -g: %v", err)
	}
	if count != 2 {
		t.Fatalf("undid %d records, want 2", count)
	}
	for _, path := range []string{"x.txt", "y.txt"} {
		if exists, _ := w.ExistsFile(path); exists {
			t.Errorf("%s survived undo -g", path)
		}
	}
}

func TestAmpersandStillRejectedByManager(t *testing.T) {
	manager, _, _ := newManager(t, nil)
	reply := manager.Run(context.Background(), "echo a & echo b", "")
	if reply.Err == nil || !strings.Contains(reply.Err.Error(), "background") {
		t.Fatalf("a & b error = %v", reply.Err)
	}
}
