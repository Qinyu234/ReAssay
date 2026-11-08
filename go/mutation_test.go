package main

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"
)

// Mutation testing, opt-in: it copies the package once per mutant and runs the
// whole suite in the copy, so it costs minutes.
//
//	REASSAY_MUTATE=1 go test -run TestMutants -timeout 30m .
//
// Each mutant flips one decision that a contract test is supposed to pin. The run
// is red if any mutant survives: a surviving mutant is a blind spot, not a style
// opinion. Skipping is reported, not silent — a pattern that no longer matches
// means the code moved, and a stale mutant is a check that stopped checking.
//
// The working tree is never touched: every mutant is applied to a copy under
// .tools/mutwork, which is removed afterwards.

type mutant struct {
	file string
	old  string
	new  string
	why  string
}

var mutants = []mutant{
	{"store.go", "if format.FormatVersion != FormatVersion {", "if format.FormatVersion == FormatVersion {",
		"a format mismatch must be refused"},
	{"store.go", "if header.Prev != j.lastHash {", "if header.Prev == j.lastHash {",
		"the chain must be checked on load"},
	{"world.go", "if have := current[change.Path]; have != change.Before {", "if have := current[change.Path]; have == change.Before {",
		"a frame computed against a moved world must be refused"},
	{"exec.go", "if rule != RuleGrantMatch {", "if rule == RuleGrantMatch {",
		"authorization must default to deny"},
	{"kernel.go", "if !g.Covers(paths) {", "if g.Covers(paths) {",
		"a grant's scope must be enforced"},
	{"exec.go", "if inv.Base != \"\" {", "if inv.Base == \"\" {",
		"a caller that names its base must be held to it"},
	{"broker.go", "if attempts[len(attempts)-1].Terminal() {", "if !attempts[len(attempts)-1].Terminal() {",
		"a settled delivery must not read as pending"},
	{"cap_core.go", "if c.Mutates && c.Inverse == nil {", "if c.Mutates || c.Inverse == nil {",
		"a mutating capability without an inverse must fail registration"},
	{"cap_write.go", "if !m.Existed() {\n\t\t\t\t// Nothing was there before: removing the name is the original", "if m.Existed() {\n\t\t\t\t// Nothing was there before: removing the name is the original",
		"undoing a creation must remove the name"},
	{"cap_path.go", "if _, exists := j.World[to]; exists {", "if _, exists := j.World[to]; !exists {",
		"move must not overwrite an existing name"},
	{"retry.go", "CodeConflictIrreversible: true,", "",
		"an irreversible conflict must never be retried"},
	{"edit.go", "if frame.BackwardCmd == \"\" {", "if frame.BackwardCmd != \"\" {",
		"a frame with no recorded inverse cannot be undone"},
	{"command.go", "if !metaAccepted(cap.Meta, name) {", "if metaAccepted(cap.Meta, name) {",
		"a flag the capability never declared must be refused at the door"},
	{"command.go", "if m.ID == want {", "if m.ID != want {",
		"a chosen version must be one the word actually has"},
	{"command.go", "delete(meta, MetaManifest)", "",
		"the version flag must not reach the capability as an argument"},
	{"main.go", "if out.Effect != EffectOK {", "if out.Effect == EffectOK {",
		"a batch must stop at the step that did not apply"},
	{"main.go", "if request.Contract != \"\" && request.Contract != Contract() {",
		"if request.Contract != \"\" && request.Contract == Contract() {",
		"a caller that names another vocabulary must be refused"},
	{"world_disk.go", `fmt.Fprintf(digest, "%s=%s\n", key, files[key])`, `fmt.Fprintf(digest, "%s\n", files[key])`,
		"a digest must cover the key, not only the value"},
	{"world_disk.go", "if have != change.Before {", "if have == change.Before {",
		"an external edit must block the write"},
	{"world_disk.go", `if change.After == "" {`, `if change.After != "" {`,
		"a removed key must delete the file"},
	{"world_disk.go", "if ignored(rules, rel, true) {", "if !ignored(rules, rel, true) {",
		"an ignored directory must not be walked"},
	{"ignore.go", "verdict = !rule.negate", "verdict = rule.negate",
		"a negated ignore rule must un-ignore"},
	{"replay.go", "baseDigest == variantDigest,", "baseDigest != variantDigest,",
		"a replay step must compare states, not assume sameness"},
	{"replay.go", "report.Reproduced = baseDigest == recordedDigest", "report.Reproduced = baseDigest != recordedDigest",
		"reproduced means the arm's digest equals the recorded one"},
	{"cap_core.go", "result.Backward = text", "_ = text",
		"a committed change must carry its inverse text"},
	{"exec.go", "if len(out) <= maxResultBytes {", "if len(out) >= maxResultBytes {",
		"an observation must be capped, and a short one must not be marked as cut"},
	{"cap_observe.go", "offset = n", "offset = n - 1",
		"a page must start at the line the caller named"}, {"exec.go", "if cap.External {", "if !cap.External {",
		"an external change must be recorded, not written twice"},
	{"world_disk.go", "code = exitErr.ExitCode()", "code = 0",
		"a failing command must report its exit code"},
}

func TestMutants(t *testing.T) {
	if os.Getenv("REASSAY_MUTATE") == "" {
		t.Skip("set REASSAY_MUTATE=1 to run mutation testing (minutes: one copy and one suite run per mutant)")
	}
	root, err := filepath.Abs(".")
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(root, "..", ".tools")
	// One run gets its own directory: a fixed name collides with a previous run
	// that is still winding down, and then the whole stage fails on a file lock
	// instead of on a mutant.
	runDir := filepath.Join(base, fmt.Sprintf("mutwork-%d", os.Getpid()))
	if err := os.RemoveAll(runDir); err != nil {
		t.Fatalf("clear %s: %v", runDir, err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(runDir) })

	// Baseline first: the copy has to pass unmutated, or every mutant would be
	// "killed" by a broken harness instead of by a test. This is also what caught
	// the harness inheriting REASSAY_MUTATE and re-running itself in the copy.
	baseline := filepath.Join(runDir, "baseline")
	if err := copyTree(root, baseline); err != nil {
		t.Fatalf("copy baseline: %v", err)
	}
	if output, err := runSuite(baseline); err != nil {
		t.Fatalf("the unmutated copy must pass; the harness is broken, not the code:\n%s", tail(output, 20))
	}
	t.Log("baseline ok (the copy runs green unmutated)")

	// One copy per mutant so several can run at once: the suite takes about a
	// minute, so doing eleven of them one after another is the whole cost of this
	// stage. A copy is ~1 MB, mostly the embedded UI.
	workers := runtime.NumCPU() / 2
	if workers > 4 {
		workers = 4
	}
	if workers < 1 {
		workers = 1
	}

	var (
		mu       sync.Mutex
		killed   int
		survived int
		skipped  int
		wg       sync.WaitGroup
		sem      = make(chan struct{}, workers)
	)
	for i, m := range mutants {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, m mutant) {
			defer wg.Done()
			defer func() { <-sem }()
			work := filepath.Join(runDir, fmt.Sprintf("mutant-%02d", i))
			defer os.RemoveAll(work)
			if err := copyTree(root, work); err != nil {
				t.Errorf("copy for %s: %v", m.why, err)
				return
			}
			path := filepath.Join(work, m.file)
			original, err := os.ReadFile(path)
			if err != nil {
				t.Errorf("read %s: %v", m.file, err)
				return
			}
			if !strings.Contains(string(original), m.old) {
				t.Errorf("SKIP %s: pattern gone (%s) — the mutant stopped checking", m.why, m.file)
				mu.Lock()
				skipped++
				mu.Unlock()
				return
			}
			if err := os.WriteFile(path, []byte(strings.Replace(string(original), m.old, m.new, 1)), 0o644); err != nil {
				t.Errorf("write %s: %v", m.file, err)
				return
			}
			started := time.Now()
			output, runErr := runSuite(work)
			spent := time.Since(started).Round(time.Second)
			if runErr == nil {
				mu.Lock()
				survived++
				mu.Unlock()
				t.Errorf("SURVIVED %s — contract tests have a blind spot in %s\n%s",
					m.why, m.file, tail(output, 20))
				return
			}
			mu.Lock()
			killed++
			mu.Unlock()
			// A mutant can be killed by failing fast or by wedging the code until
			// the test timeout; both are kills, but they are different findings,
			// so the log says which.
			how := "failed"
			if bytes.Contains(output, []byte("test timed out")) {
				how = "timed out"
			}
			t.Logf("KILLED   %s (%s, %s)", m.why, how, spent)
		}(i, m)
	}
	wg.Wait()
	t.Logf("killed=%d survived=%d skipped=%d", killed, survived, skipped)
}

// runSuite runs the whole suite in one copy. The mutation env var is cleared
// explicitly: the child would otherwise inherit it and run this harness again
// inside the copy, which is a fork bomb that looks exactly like "every mutant
// times out".
func runSuite(dir string) ([]byte, error) {
	cmd := exec.Command("go", "test", "-count=1", "-timeout", "3m", ".")
	cmd.Dir = dir
	cmd.Env = append(os.Environ(), "REASSAY_MUTATE=")
	return cmd.CombinedOutput()
}

// copyTree copies the package so a mutant can be applied without touching the
// working tree. Build products and the coverage profile are left behind.
func copyTree(src, dst string) error {
	entries, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dst, 0o755); err != nil {
		return err
	}
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() {
			if name == "static" {
				if err := copyTree(filepath.Join(src, name), filepath.Join(dst, name)); err != nil {
					return err
				}
			}
			continue
		}
		switch {
		case strings.HasSuffix(name, ".go"),
			name == "go.mod",
			strings.HasSuffix(name, ".html"),
			strings.HasSuffix(name, ".css"),
			strings.HasSuffix(name, ".js"),
			strings.HasSuffix(name, ".LICENSE"):
		default:
			continue
		}
		body, err := os.ReadFile(filepath.Join(src, name))
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dst, name), body, 0o644); err != nil {
			return err
		}
	}
	return nil
}

// tail keeps the failure readable: the first line of a Go test failure is the
// package line, and the reason is at the end.
func tail(output []byte, lines int) string {
	text := strings.TrimRight(string(output), "\n")
	parts := strings.Split(text, "\n")
	if len(parts) > lines {
		parts = parts[len(parts)-lines:]
	}
	return strings.Join(parts, "\n")
}
