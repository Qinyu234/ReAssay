package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestExecRunsAndReportsTheExitCode: a command's answer is its output plus the
// code, because "it ran" and "it worked" are different facts.
// requireShell skips when the resolved shell cannot start under this parent. The
// MSYS runtime refuses its shared memory when the process tree is sandboxed, and
// that is a property of the host, not of the capability: CI runs these tests from
// a normal process.
func requireShell(t *testing.T) {
	t.Helper()
	out, err := exec.Command(shellPath(), "-c", "exit 0").CombinedOutput()
	if err != nil && strings.Contains(string(out), "fatal error") && strings.Contains(string(out), "msys") {
		t.Skipf("this host cannot start the shell from a Go process: %s", strings.TrimSpace(string(out)))
	}
}

func TestExecRunsAndReportsTheExitCode(t *testing.T) {
	requireShell(t)
	server, _ := openTreeServer(t, map[string]string{"a.md": "x\n"})
	grantManifest(t, server, "exec@v1")

	out := runText(t, server, `exec "echo hello"`)
	if out.Effect != EffectOK {
		t.Fatalf("exec must run, got %+v", out)
	}
	got := string(out.Out)
	if !strings.Contains(got, "hello") || !strings.Contains(got, "exit=0") {
		t.Fatalf("exec must report output and exit code, got %q", got)
	}

	failed := runText(t, server, `exec "exit 3"`)
	if got := string(failed.Out); !strings.Contains(got, "exit=3") {
		t.Fatalf("a failing command must report its code, got %q", got)
	}
}

// TestExecRecordsTheFilesItChanged: a process is not undoable, but what it left
// behind is history. The frame is committed without being written back.
func TestExecRecordsTheFilesItChanged(t *testing.T) {
	requireShell(t)
	server, worldDir := openTreeServer(t, map[string]string{"a.md": "x\n"})
	grantManifest(t, server, "exec@v1")
	before := len(server.Journal.Snapshots())

	out := runText(t, server, `exec "printf hello > made.txt"`)
	if out.Effect != EffectOK {
		t.Fatalf("exec must run, got %+v", out)
	}
	if !strings.Contains(string(out.Out), "changed=1") {
		t.Fatalf("the result must count the changes, got %q", string(out.Out))
	}
	if body, err := os.ReadFile(filepath.Join(worldDir, "made.txt")); err != nil || string(body) != "hello" {
		t.Fatalf("the command must have written the file, got %q / %v", body, err)
	}
	if got := len(server.Journal.Snapshots()); got != before+1 {
		t.Fatalf("the change must be recorded as one frame, %d -> %d", before, got)
	}
	world, err := server.World.Current()
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := world["made.txt"]; !ok {
		t.Fatalf("the changed file must be in the world, got %v", sortedKeys(world))
	}
}

// TestExecTimesOut: a command that never returns is a failure, not a hang. The
// runtime kills it and says so.
func TestExecTimesOut(t *testing.T) {
	requireShell(t)
	server, _ := openTreeServer(t, map[string]string{"a.md": "x\n"})
	grantManifest(t, server, "exec@v1")

	out := runText(t, server, `exec "sleep 5" @timeout=1`)
	got := string(out.Out)
	if !strings.Contains(got, "timed out") {
		t.Fatalf("a killed command must say it timed out, got %q", got)
	}
	if strings.Contains(got, "exit=0") {
		t.Fatalf("a timed-out command must not report success, got %q", got)
	}
}

// TestExecNeedsAWorldRoot: the demo world is a table with no directory, so there
// is nowhere to run. Refusing is the honest answer.
func TestExecNeedsAWorldRoot(t *testing.T) {
	server, err := OpenServer(t.TempDir(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	out := runText(t, server, `exec "echo hi"`)
	if out.Effect != EffectFail {
		t.Fatalf("exec without a root must fail, got %+v", out)
	}
}
