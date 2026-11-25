package bash

import (
	"context"
	"os"
	osexec "os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"reassay/world"
)

func stubFingerprints(t *testing.T, digests ...string) *int {
	t.Helper()
	original := takeFingerprint
	t.Cleanup(func() { takeFingerprint = original })
	calls := 0
	takeFingerprint = func(*world.World) (world.StateFingerprint, error) {
		digest := digests[len(digests)-1]
		if calls < len(digests) {
			digest = digests[calls]
		}
		calls++
		return world.StateFingerprint{Digest: digest}, nil
	}
	return &calls
}

func TestGuardRejectsWhenStateFingerprintChanges(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	chain, err := world.OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("echo before", nil); err != nil {
		t.Fatal(err)
	}
	beforeHead, err := chain.Head()
	if err != nil {
		t.Fatal(err)
	}

	calls := stubFingerprints(t, "AAAAAAAA", "BBBBBBBB")

	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(), []string{"go", "version"}, nil)
	if err == nil {
		t.Fatal("state fingerprint changed but the external program was not rejected")
	}
	if *calls != 2 {
		t.Fatalf("fingerprint computed %d times, want once before and once after the run", *calls)
	}
	if len(pairs) != 0 {
		t.Fatalf("the rejected external program still produced %d instruction pairs", len(pairs))
	}
	if exit != 1 {
		t.Fatalf("exit = %d, want 1", exit)
	}
	after, headErr := chain.Head()
	if headErr != nil {
		t.Fatal(headErr)
	}
	if after != beforeHead {
		t.Fatalf("chain grew: head %d -> %d", beforeHead, after)
	}
	for _, want := range []string{"state fingerprint changed", "not recorded in the command chain", "Why this is dangerous", "Recovery"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("refusal text is missing %q:\n%s", want, err)
		}
	}
}

func TestGuardAllowsExternalWhenStateIsStable(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	stubFingerprints(t, "SAME")

	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(), []string{"go", "version"}, nil)
	if err != nil {
		t.Fatalf("rejected even though the state did not change: %v", err)
	}
	if exit != 0 {
		t.Fatalf("exit = %d", exit)
	}
	if len(pairs) != 0 {
		t.Fatalf("go version must not produce instruction pairs: %v", pairs)
	}
}

func linkCommand(link, target string) []string {
	if runtime.GOOS == "windows" {
		return []string{"cmd", "/c", "mklink", "/J", link, target}
	}
	return []string{"ln", "-s", target, link}
}

func makeLink(t *testing.T, w *world.World, name string) {
	t.Helper()
	target := filepath.Join(w.Root(), "target")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	args := linkCommand(filepath.Join(w.Root(), name), target)
	cmd := osexec.Command(args[0], args[1:]...)
	cmd.Dir = w.Root()
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("this environment cannot create links (%v): %s", err, output)
	}
}

func TestScanLinksFindsLinks(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	links, err := scanLinks(w)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Fatalf("links exist in an empty world: %v", links)
	}

	makeLink(t, w, "evil-link")
	links, err = scanLinks(w)
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0] != "evil-link" {
		t.Fatalf("links = %v, want [evil-link]", links)
	}
}

func TestGuardRejectsNewLinks(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(w.Root(), "target")
	if err := os.MkdirAll(target, 0o755); err != nil {
		t.Fatal(err)
	}
	stubFingerprints(t, "SAME")

	args := linkCommand(filepath.Join(w.Root(), "evil-link"), target)
	output, _, pairs, err := runExternal(context.Background(), w, "", testMount(), args, nil)
	if err == nil {
		if _, statErr := os.Lstat(filepath.Join(w.Root(), "evil-link")); statErr != nil {
			t.Skipf("this environment cannot create links: %s", output)
		}
		t.Fatal("the external program created a link but was not rejected")
	}
	if len(pairs) != 0 {
		t.Fatalf("the rejected link change still produced %d instruction pairs", len(pairs))
	}
	if !strings.Contains(err.Error(), "evil-link") || !strings.Contains(err.Error(), "not recorded in the command chain") {
		t.Fatalf("refusal text does not name the link:\n%s", err)
	}
}

func markerCommand(marker string) []string {
	if runtime.GOOS == "windows" {
		return []string{"cmd", "/c", "echo marker>" + marker}
	}
	return []string{"sh", "-c", "echo marker > " + marker}
}

func TestExternalRefusesOverFileLimitBeforeRun(t *testing.T) {
	w, err := world.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a.txt", "b.txt"} {
		if err := w.WriteBytes(name, []byte(name)); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("REASSAY_MAX_FILES", "1")

	marker := "program-ran.txt"
	_, exit, pairs, err := runExternal(context.Background(), w, "", testMount(), markerCommand(marker), nil)
	if err == nil {
		t.Fatal("file count exceeded the limit but the external program was not rejected")
	}
	if exit != 1 {
		t.Fatalf("exit = %d, want 1", exit)
	}
	if len(pairs) != 0 {
		t.Fatalf("the rejected external program still produced %d instruction pairs", len(pairs))
	}
	if _, statErr := os.Stat(filepath.Join(w.Root(), marker)); !os.IsNotExist(statErr) {
		t.Fatalf("the program ran before the refusal; marker exists (stat err = %v)", statErr)
	}
	for _, want := range []string{"REASSAY_MAX_FILES", "2", "1", "The program was not run"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("refusal text is missing %q:\n%s", want, err)
		}
	}
}
