package git

import (
	"context"
	"errors"
	"strings"
	"testing"
)

// fakeRunner records the exact argv it was given. Asserting the argv is the only way to prove
// the no-shell claim: a slice of arguments cannot be re-split, so "no shell" reduces to
// "argv[0] is the binary and every later element is a single argument".
type fakeRunner struct {
	argv   []string
	calls  int
	stdout []byte
	diag   string
	err    error
}

// Run implements Runner.
func (f *fakeRunner) Run(_ context.Context, argv []string) ([]byte, string, error) {
	f.calls++
	f.argv = append([]string(nil), argv...)
	return f.stdout, f.diag, f.err
}

// allowAllGate authorises every path.
type allowAllGate struct {
	checked []string
	deny    map[string]bool
}

// CheckRead implements Gate.
func (g *allowAllGate) CheckRead(_ context.Context, p string) error {
	g.checked = append(g.checked, p)
	if g.deny[p] {
		return errors.New("denied")
	}
	return nil
}

// newRepo builds a Repo over a fake runner.
func newRepo(t *testing.T) (*Repo, *fakeRunner, *allowAllGate) {
	t.Helper()
	runner := &fakeRunner{}
	gate := &allowAllGate{deny: map[string]bool{}}
	repo, err := New(Options{
		GitBinary: "git",
		Workdir:   "/repo",
		Gate:      gate,
		Runner:    runner,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return repo, runner, gate
}

// TestArgvShape asserts the exact argv for every verb. Each expectation includes the literal
// "--" separator where a path follows, since that is the flag-injection defence.
func TestArgvShape(t *testing.T) {
	cases := []struct {
		name string
		run  func(t *testing.T, repo *Repo)
		want []string
	}{
		{
			name: "status",
			run: func(t *testing.T, r *Repo) {
				if _, err := r.Status(context.Background()); err != nil {
					t.Fatalf("Status: %v", err)
				}
			},
			want: []string{"git", "-C", "/repo", "status",
				"--porcelain=v1", "-z", "--untracked-files=normal", "--"},
		},
		{
			name: "diff with paths",
			run: func(t *testing.T, r *Repo) {
				if _, err := r.Diff(context.Background(), DiffArgs{Paths: []string{"a.txt"}}); err != nil {
					t.Fatalf("Diff: %v", err)
				}
			},
			want: []string{"git", "-C", "/repo", "diff",
				"--no-color", "--no-ext-diff", "--no-textconv", "--", "a.txt"},
		},
		{
			name: "diff staged",
			run: func(t *testing.T, r *Repo) {
				if _, err := r.Diff(context.Background(), DiffArgs{Staged: true}); err != nil {
					t.Fatalf("Diff: %v", err)
				}
			},
			want: []string{"git", "-C", "/repo", "diff",
				"--no-color", "--no-ext-diff", "--no-textconv", "--cached"},
		},
		{
			name: "log with limit",
			run: func(t *testing.T, r *Repo) {
				if _, err := r.Log(context.Background(), LogArgs{Limit: 7, Oneline: true}); err != nil {
					t.Fatalf("Log: %v", err)
				}
			},
			want: []string{"git", "-C", "/repo", "log", "--no-color", "-n", "7", "--oneline"},
		},
		{
			name: "ls-files",
			run: func(t *testing.T, r *Repo) {
				if _, err := r.LsFiles(context.Background(), nil); err != nil {
					t.Fatalf("LsFiles: %v", err)
				}
			},
			want: []string{"git", "-C", "/repo", "ls-files", "-z"},
		},
		{
			name: "rev-parse",
			run: func(t *testing.T, r *Repo) {
				if _, err := r.RevParse(context.Background(), "HEAD"); err != nil {
					t.Fatalf("RevParse: %v", err)
				}
			},
			want: []string{"git", "-C", "/repo", "rev-parse",
				"--verify", "--end-of-options", "HEAD^{commit}"},
		},
		{
			name: "repo root",
			run: func(t *testing.T, r *Repo) {
				if _, err := r.RepoRoot(context.Background()); err != nil {
					t.Fatalf("RepoRoot: %v", err)
				}
			},
			want: []string{"git", "-C", "/repo", "rev-parse", "--show-toplevel"},
		},
		{
			name: "show",
			run: func(t *testing.T, r *Repo) {
				if _, err := r.Show(context.Background(), "HEAD"); err != nil {
					t.Fatalf("Show: %v", err)
				}
			},
			want: []string{"git", "-C", "/repo", "show",
				"--no-color", "--no-ext-diff", "--no-textconv", "--format=fuller", "--", "HEAD"},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo, runner, _ := newRepo(t)
			tc.run(t, repo)
			if !equalArgv(runner.argv, tc.want) {
				t.Fatalf("argv = %q, want %q", runner.argv, tc.want)
			}
		})
	}
}

// TestLogLimitClamping pins the default and the maximum.
func TestLogLimitClamping(t *testing.T) {
	cases := []struct{ in, want int }{
		{0, DefaultLogLimit},
		{-1, DefaultLogLimit},
		{1, 1},
		{MaxLogLimit, MaxLogLimit},
		{MaxLogLimit + 1, MaxLogLimit},
	}
	for _, tc := range cases {
		repo, runner, _ := newRepo(t)
		if _, err := repo.Log(context.Background(), LogArgs{Limit: tc.in}); err != nil {
			t.Fatalf("Log(%d): %v", tc.in, err)
		}
		// argv is: git -C /repo log --no-color -n <count>
		got := runner.argv[6]
		if got != itoa(tc.want) {
			t.Fatalf("Log(%d) passed -n %s, want %d (argv %q)", tc.in, got, tc.want, runner.argv)
		}
	}
}

// TestPathValidationRefusals proves every hostile path shape is refused before a process
// exists, so a refusal costs no exec.
func TestPathValidationRefusals(t *testing.T) {
	bad := []struct {
		name string
		path string
	}{
		{"parent traversal", "../etc/passwd"},
		{"nested traversal", "a/../../b"},
		{"absolute", "/etc/passwd"},
		{"drive letter", "C:/windows"},
		{"backslash", `a\b`},
		{"empty", ""},
		{"too long", strings.Repeat("a", maxPathBytes+1)},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			repo, runner, gate := newRepo(t)
			_, err := repo.Diff(context.Background(), DiffArgs{Paths: []string{tc.path}})
			if !errors.Is(err, ErrInvalidArg) {
				t.Fatalf("got %v, want ErrInvalidArg", err)
			}
			if runner.calls != 0 {
				t.Fatal("a refused path reached the runner")
			}
			if len(gate.checked) != 0 {
				t.Fatal("a lexical refusal should not reach the Gate")
			}
		})
	}
}

// TestGateRefusalPreventsExec proves the Gate is consulted before the process.
func TestGateRefusalPreventsExec(t *testing.T) {
	repo, runner, gate := newRepo(t)
	gate.deny["secret.txt"] = true
	_, err := repo.Diff(context.Background(), DiffArgs{Paths: []string{"secret.txt"}})
	if err == nil {
		t.Fatal("expected a gate refusal")
	}
	if runner.calls != 0 {
		t.Fatal("the runner ran despite a gate refusal")
	}
	if len(gate.checked) != 1 || gate.checked[0] != "secret.txt" {
		t.Fatalf("gate checked %v", gate.checked)
	}
}

// TestPathCountCap proves the argv stays bounded.
func TestPathCountCap(t *testing.T) {
	repo, runner, _ := newRepo(t)
	paths := make([]string, maxPathCount+1)
	for i := range paths {
		paths[i] = "p" + itoa(i)
	}
	_, err := repo.Diff(context.Background(), DiffArgs{Paths: paths})
	if !errors.Is(err, ErrInvalidArg) {
		t.Fatalf("got %v, want ErrInvalidArg", err)
	}
	if runner.calls != 0 {
		t.Fatal("an over-long path list reached the runner")
	}
}

// TestRevisionValidation pins the closed revision character set and the flag-injection
// defences.
func TestRevisionValidation(t *testing.T) {
	good := []string{"HEAD", "main", "origin/main", "v1.0.0", "HEAD~1", "abc123", "refs/heads/x"}
	for _, rev := range good {
		t.Run("accept "+rev, func(t *testing.T) {
			repo, runner, _ := newRepo(t)
			if _, err := repo.RevParse(context.Background(), rev); err != nil {
				t.Fatalf("RevParse(%q): %v", rev, err)
			}
			if runner.calls != 1 {
				t.Fatalf("runner calls = %d, want 1", runner.calls)
			}
		})
	}
	bad := []struct {
		name string
		rev  string
	}{
		{"flag injection", "--upload-pack=/bin/sh"},
		{"path spec", "HEAD:a.txt"},
		{"reflog", "HEAD@{1}"},
		{"empty", ""},
		{"space", "HEAD main"},
		{"semicolon", "HEAD;rm"},
		{"dollar", "$(whoami)"},
		{"backtick", "`id`"},
		{"newline", "HEAD\nmain"},
		{"too long", strings.Repeat("a", maxRevisionBytes+1)},
	}
	for _, tc := range bad {
		t.Run("refuse "+tc.name, func(t *testing.T) {
			repo, runner, _ := newRepo(t)
			_, err := repo.RevParse(context.Background(), tc.rev)
			if !errors.Is(err, ErrInvalidArg) {
				t.Fatalf("got %v, want ErrInvalidArg", err)
			}
			if runner.calls != 0 {
				t.Fatal("an invalid revision reached the runner")
			}
		})
	}
}

// TestPushIsTierGated proves push consults the Gate and then refuses, and that its tier is 3.
func TestPushIsTierGated(t *testing.T) {
	if got := VerbPush.Tier(); got != Tier3 {
		t.Fatalf("push tier = %d, want %d", got, Tier3)
	}
	if got := VerbStatus.Tier(); got != Tier2 {
		t.Fatalf("status tier = %d, want %d", got, Tier2)
	}
	repo, runner, gate := newRepo(t)
	err := repo.Push(context.Background(), []string{"a.txt"})
	if !errors.Is(err, ErrTierGated) {
		t.Fatalf("got %v, want ErrTierGated", err)
	}
	if runner.calls != 0 {
		t.Fatal("push executed something")
	}
	if len(gate.checked) != 1 {
		t.Fatalf("push did not consult the Gate: %v", gate.checked)
	}
}

// TestVerbAllowlist proves a verb outside the set cannot build an argv. It reaches the guard
// through buildArgv directly, which is what every verb function calls.
func TestVerbAllowlist(t *testing.T) {
	repo, _, _ := newRepo(t)
	if _, err := repo.buildArgv(Verb("config")); !errors.Is(err, ErrVerbNotAllowed) {
		t.Fatalf("config verb accepted: %v", err)
	}
	if _, err := repo.buildArgv(Verb("submodule")); !errors.Is(err, ErrVerbNotAllowed) {
		t.Fatalf("submodule verb accepted: %v", err)
	}
	for _, v := range []Verb{VerbStatus, VerbDiff, VerbLog, VerbRevParse, VerbShow, VerbLsFiles, VerbPush} {
		if _, err := repo.buildArgv(v); err != nil {
			t.Fatalf("allowlisted verb %q refused: %v", v, err)
		}
	}
}

// TestPorcelainParsing pins the status parser, including a path containing a space and the
// -z NUL framing.
func TestPorcelainParsing(t *testing.T) {
	out := []byte("## main...origin/main\x00" +
		" M a.txt\x00" +
		"?? new file.txt\x00" +
		"A  staged.txt\x00")
	res := parsePorcelain(out)
	if res.Branch != "main" {
		t.Fatalf("branch = %q, want main", res.Branch)
	}
	want := []StatusEntry{
		{X: ' ', Y: 'M', Path: "a.txt"},
		{X: '?', Y: '?', Path: "new file.txt"},
		{X: 'A', Y: ' ', Path: "staged.txt"},
	}
	if len(res.Entries) != len(want) {
		t.Fatalf("entries = %+v, want %+v", res.Entries, want)
	}
	for i := range want {
		if res.Entries[i] != want[i] {
			t.Fatalf("entry %d = %+v, want %+v", i, res.Entries[i], want[i])
		}
	}
}

// TestPorcelainDetached pins the detached-HEAD and no-commits headers.
func TestPorcelainDetached(t *testing.T) {
	cases := []struct{ header, want string }{
		{"## HEAD (no branch)", "HEAD"},
		{"## No commits yet on main", "main"},
		{"## main", "main"},
		{"## main...origin/main [ahead 1]", "main"},
	}
	for _, tc := range cases {
		if got := parseBranchHeader(tc.header); got != tc.want {
			t.Fatalf("parseBranchHeader(%q) = %q, want %q", tc.header, got, tc.want)
		}
	}
}

// TestLsFilesNulSplitting proves a filename containing a newline cannot forge a second entry.
func TestLsFilesNulSplitting(t *testing.T) {
	runner := &fakeRunner{stdout: []byte("a.txt\x00weird\nname.txt\x00")}
	repo, err := New(Options{
		GitBinary: "git", Workdir: "/repo",
		Gate: &allowAllGate{deny: map[string]bool{}}, Runner: runner,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	got, err := repo.LsFiles(context.Background(), nil)
	if err != nil {
		t.Fatalf("LsFiles: %v", err)
	}
	want := []string{"a.txt", "weird\nname.txt"}
	if !equalArgv(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
}

// TestRunErrorCarriesDiagnostic proves a failed command's stderr tail reaches the error.
func TestRunErrorCarriesDiagnostic(t *testing.T) {
	runner := &fakeRunner{err: errors.New("exit status 128"), diag: "fatal: not a git repository"}
	repo, err := New(Options{
		GitBinary: "git", Workdir: "/repo",
		Gate: &allowAllGate{deny: map[string]bool{}}, Runner: runner,
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	_, err = repo.Status(context.Background())
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "fatal: not a git repository") {
		t.Fatalf("error does not carry the diagnostic: %v", err)
	}
}

// TestCappedBuffer pins the output cap: exactly at the limit is fine, one byte over reports
// overflow without growing.
func TestCappedBuffer(t *testing.T) {
	c := &cappedBuffer{limit: 4}
	if _, err := c.Write([]byte("abcd")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if c.overflowed {
		t.Fatal("exactly-at-limit write reported overflow")
	}
	if _, err := c.Write([]byte("e")); err != nil {
		t.Fatalf("write: %v", err)
	}
	if !c.overflowed {
		t.Fatal("over-limit write did not report overflow")
	}
	if c.buf.Len() != 4 {
		t.Fatalf("buffer grew to %d, want 4", c.buf.Len())
	}
}

// TestNewRequiresGateAndWorkdir proves construction fails closed.
func TestNewRequiresGateAndWorkdir(t *testing.T) {
	if _, err := New(Options{Gate: &allowAllGate{}}); err == nil {
		t.Fatal("empty workdir accepted")
	}
	if _, err := New(Options{Workdir: "/repo"}); err == nil {
		t.Fatal("nil gate accepted")
	}
}

// equalArgv compares two argv slices exactly.
func equalArgv(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// itoa renders a non-negative int.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
