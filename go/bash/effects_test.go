package bash

import (
	"context"
	osexec "os/exec"
	"strings"
	"testing"

	"reassay/world"
)

func requireGit(t *testing.T) {
	t.Helper()
	if _, err := osexec.LookPath("git"); err != nil {
		t.Skipf("git is not available on this machine: %v", err)
	}
}

func runGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := osexec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Dir = dir
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, output)
	}
	return strings.TrimSpace(string(output))
}

func initRepo(t *testing.T, w *world.World) string {
	t.Helper()
	dir := w.Root()
	runGit(t, dir, "init")
	if err := w.WriteBytes("a.txt", []byte("one\n")); err != nil {
		t.Fatal(err)
	}
	runGit(t, dir, "add", "a.txt")
	runGit(t, dir, "-c", "user.email=test@example.invalid", "-c", "user.name=test",
		"commit", "-m", "one")
	return runGit(t, dir, "rev-parse", "HEAD")
}

func TestEffectIsRecorded(t *testing.T) {
	requireGit(t)
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	oldHead := initRepo(t, w)

	if err := w.WriteBytes("b.txt", []byte("two\n")); err != nil {
		t.Fatal(err)
	}
	runGit(t, w.Root(), "add", "b.txt")

	args := []string{"git", "-c", "user.email=test@example.invalid", "-c", "user.name=test",
		"commit", "-m", "two"}
	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(), args, nil)
	if err != nil {
		t.Fatalf("git commit failed: %v", err)
	}
	if exit != 0 {
		t.Fatalf("git commit exit = %d", exit)
	}
	if len(pairs) != 1 {
		t.Fatalf("got %d instruction pairs, want exactly one effect record: %+v", len(pairs), pairs)
	}
	forward := pairs[0].Forward
	if forward.Kind != world.KindExtEffect {
		t.Fatalf("forward kind = %s, want %s", forward.Kind, world.KindExtEffect)
	}
	if pairs[0].Inverse.Kind != world.KindExtEffectUndo {
		t.Fatalf("inverse kind = %s, want %s", pairs[0].Inverse.Kind, world.KindExtEffectUndo)
	}
	effect, err := world.ParseEffect(forward)
	if err != nil {
		t.Fatal(err)
	}
	if effect.Tier != 1 || effect.Resource != "git" {
		t.Fatalf("effect = %+v, want a tier 1 git effect", effect)
	}
	if effect.Before != oldHead {
		t.Fatalf("Before = %q, want old HEAD %q", effect.Before, oldHead)
	}
	if effect.After == oldHead || effect.After == "" {
		t.Fatalf("After = %q, HEAD should have changed after the commit", effect.After)
	}
	for _, want := range []string{"reset --hard", oldHead} {
		if !strings.Contains(effect.Compensation, want) {
			t.Fatalf("compensation command %q does not contain %q", effect.Compensation, want)
		}
	}
}

func TestGitStatusRecordsNoEffect(t *testing.T) {
	requireGit(t)
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	initRepo(t, w)

	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(),
		[]string{"git", "status", "--porcelain"}, nil)
	if err != nil {
		t.Fatalf("git status failed: %v", err)
	}
	if exit != 0 {
		t.Fatalf("git status exit = %d", exit)
	}
	if len(pairs) != 0 {
		t.Fatalf("a read-only command produced %d instruction pairs: %+v", len(pairs), pairs)
	}
}

func TestEffectForCurlIsTier2(t *testing.T) {
	args := []string{"curl", "-X", "POST", "https://example.test/x"}
	effects := effectFor("curl", args, ".", resourceState{valid: true}, resourceState{valid: true})
	if len(effects) != 1 {
		t.Fatalf("effects = %+v, want exactly one", effects)
	}
	effect := effects[0]
	if effect.Tier != 2 || effect.Resource != "net" {
		t.Fatalf("effect = %+v, want a tier 2 net effect", effect)
	}
	if effect.Compensation != "" {
		t.Fatalf("tier 2 must not have a compensation action: %q", effect.Compensation)
	}
	if !strings.Contains(effect.Identity, "curl") {
		t.Fatalf("Identity = %q, want the original command line", effect.Identity)
	}
	if effect.Why == "" {
		t.Fatal("tier 2 must set Why")
	}
}

func TestEffectForGitPushIsTier2(t *testing.T) {
	state := resourceState{valid: true, head: "head", dirty: ""}
	effects := effectFor("git", []string{"git", "push", "origin", "main"}, ".", state, state)
	if len(effects) != 1 {
		t.Fatalf("effects = %+v, want one push effect", effects)
	}
	if effects[0].Tier != 2 || effects[0].Compensation != "" {
		t.Fatalf("push effect = %+v, want tier 2 with no compensation", effects[0])
	}
	if !strings.Contains(effects[0].Why, "remote") {
		t.Fatalf("Why = %q, should explain that the remote is invisible", effects[0].Why)
	}
}

func TestObservationsSwallowErrors(t *testing.T) {
	requireGit(t)
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}

	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(),
		[]string{"git", "status", "--porcelain"}, nil)
	if err != nil {
		t.Fatalf("observation failure turned the user command into an error: %v", err)
	}
	if exit == 0 {
		t.Fatal("git status should fail outside a repository")
	}
	if len(pairs) != 0 {
		t.Fatalf("recorded %d effects despite seeing no repository: %+v", len(pairs), pairs)
	}
}

func TestEffectForGitDirtyWarns(t *testing.T) {
	before := resourceState{valid: true, head: "old", dirty: " M a.txt\n"}
	after := resourceState{valid: true, head: "new", dirty: " M a.txt\n"}
	effects := effectFor("git", []string{"git", "commit", "-m", "x"}, "sub", before, after)
	if len(effects) != 1 {
		t.Fatalf("effects = %+v", effects)
	}
	if !strings.Contains(effects[0].Why, "reset --hard") {
		t.Fatalf("Why = %q, must warn that reset --hard discards uncommitted changes", effects[0].Why)
	}
	if !strings.Contains(effects[0].Compensation, "sub") {
		t.Fatalf("Compensation = %q, should include the view path", effects[0].Compensation)
	}
}
