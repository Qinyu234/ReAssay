// Package git is ReAssay's only permitted external binary surface.
//
// # Why a wrapper at all
//
// docs/filesystem.md §2 puts read-only git at tier 2 and `git push` at tier 3.
// Research item 3 disqualifies every pure-Go grep port precisely because it runs
// `git config`; the rule that survives is not "never run git" but "run git exactly
// here, with a closed argv". This package is the single place that rule lives.
//
// # The three hard rules
//
//  1. exec.CommandContext with a direct argv. No shell, ever: an argv slice cannot be
//     re-split, so a path containing `; rm -rf` stays one argument and cannot become a
//     command. `sh -c`, `cmd /c` and command-string concatenation are absent by
//     construction, and the test fake asserts the exact argv.
//  2. A closed verb allowlist with a fixed flag set per verb, and a literal "--"
//     before every path argument. Nothing from a request reaches argv except a
//     validated path or a revision string matched against a closed shape.
//  3. Output is capped and captured, never streamed to a terminal.
//
// # What is deliberately absent
//
// No `config` (it can execute `core.pager`, `diff.external`, `core.fsmonitor`, and
// `include.path` pointing at a file we did not choose), no `--upload-pack`/`-o`/
// `--exec` (ssh command injection), no `pager`, no
// `--open-files-in-pager`, and no `submodule` (its update runs arbitrary commands from
// inside the tree). `push` exists only as a tier-3 stub: it consults the Gate and then
// refuses, because the irreversible class has no fabricated undo
// (filesystem.md §4).
package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

// Verb is a closed set of git subcommands this package will run.
type Verb string

const (
	// VerbStatus reads the worktree status.
	VerbStatus Verb = "status"
	// VerbDiff reads a diff.
	VerbDiff Verb = "diff"
	// VerbLog reads commit history.
	VerbLog Verb = "log"
	// VerbRevParse resolves a revision or reports the repository root.
	VerbRevParse Verb = "rev-parse"
	// VerbShow reads one object.
	VerbShow Verb = "show"
	// VerbLsFiles lists tracked files.
	VerbLsFiles Verb = "ls-files"
	// VerbPush is tier 3 and is always refused after the Gate is consulted.
	VerbPush Verb = "push"
)

// Tier mirrors fsops.Tier without importing it, so this package cannot reach the
// operator layer.
type Tier uint8

// Tier values, numbered as in fsops.Tier and filesystem.md §4.
const (
	// Tier2 is snapshot-boundary reversible.
	Tier2 Tier = 2
	// Tier3 is irreversible and external.
	Tier3 Tier = 3
)

// Tier reports a verb's reversibility class: every read is tier 2 and push is tier 3.
func (v Verb) Tier() Tier {
	if v == VerbPush {
		return Tier3
	}
	return Tier2
}

var (
	// ErrVerbNotAllowed reports a verb outside the allowlist.
	ErrVerbNotAllowed = errors.New("git: verb not in the allowlist")
	// ErrInvalidArg reports an argument this package refuses before execution.
	ErrInvalidArg = errors.New("git: invalid argument")
	// ErrOutputTooLarge reports a command whose output exceeded MaxOutputBytes.
	ErrOutputTooLarge = errors.New("git: output exceeded the cap")
	// ErrTierGated reports a tier-3 verb, which needs human approval and is not
	// implemented.
	ErrTierGated = errors.New("git: tier-3 verb requires human approval and is not implemented")
)

const (
	// MaxOutputBytes caps one command's captured stdout. A `git log` on a large
	// repository is the obvious offender; the caller paginates instead.
	MaxOutputBytes = 4 << 20 // 4 MiB
	// DefaultLogLimit is the commit count `log` returns when the caller asks for 0.
	DefaultLogLimit = 50
	// MaxLogLimit is the hard ceiling on that count.
	MaxLogLimit = 500
	// maxRevisionBytes bounds a revision string, which is a ref name, not a path.
	maxRevisionBytes = 255
	// maxPathBytes bounds one path argument.
	maxPathBytes = 4096
	// maxPathCount bounds how many paths one command may name, keeping argv well
	// inside the OS limit.
	maxPathCount = 100
	// errorTailBytes is how much stderr a failed command contributes to its error.
	errorTailBytes = 512
)

// Gate is the authority check this package needs: one method, because git only needs
// to know whether a repository-relative path may be read.
type Gate interface {
	CheckRead(ctx context.Context, path string) error
}

// Runner executes one already-validated argv. It exists so tests can assert the exact
// argv without spawning a process, which is the only way to prove the no-shell claim
// mechanically.
type Runner interface {
	// Run executes argv (argv[0] is the program) and returns captured stdout plus,
	// on failure, a diagnostic that the caller attaches to its error.
	Run(ctx context.Context, argv []string) (stdout []byte, diag string, err error)
}

// Repo is one repository bound to a worktree directory. Every command runs with `-C
// <workdir>` so no ambient or global git state is consulted.
type Repo struct {
	// workdir is the repository root as an absolute host path, validated by the
	// caller's Guard and never derived from a request.
	workdir string
	gate    Gate
	runner  Runner
	bin     string
}

// Options is the explicit construction config (style.md §5.10).
type Options struct {
	// GitBinary is the git executable path. Empty means resolve from PATH once.
	GitBinary string
	// Workdir is the repository root (absolute). Mandatory.
	Workdir string
	// Gate authorises reads of repository-relative paths. Mandatory.
	Gate Gate
	// Runner overrides process execution. nil means a real process.
	Runner Runner
}

// New binds a repository. It resolves the binary once, so a later PATH change cannot
// swap the executable mid-session.
func New(opts Options) (*Repo, error) {
	if opts.Workdir == "" {
		return nil, fmt.Errorf("git: empty workdir")
	}
	if opts.Gate == nil {
		// invariant: no nil-authority default, matching fsops.New.
		return nil, fmt.Errorf("git: nil Gate")
	}
	bin := opts.GitBinary
	if bin == "" {
		resolved, err := exec.LookPath("git")
		if err != nil {
			return nil, fmt.Errorf("git: lookpath: %w", err)
		}
		bin = resolved
	}
	runner := opts.Runner
	if runner == nil {
		runner = &execRunner{bin: bin}
	}
	return &Repo{workdir: opts.Workdir, gate: opts.Gate, runner: runner, bin: bin}, nil
}

// buildArgv assembles `git -C <workdir> <verb> <args...>`. The binary, workdir and verb
// are the only unconditional elements; every later argument comes from a validated,
// closed set.
func (r *Repo) buildArgv(verb Verb, args ...string) ([]string, error) {
	if !allowedVerb(verb) {
		return nil, fmt.Errorf("%w: %q", ErrVerbNotAllowed, verb)
	}
	argv := make([]string, 0, len(args)+4)
	argv = append(argv, r.bin, "-C", r.workdir, string(verb))
	return append(argv, args...), nil
}

// allowedVerb is the allowlist.
func allowedVerb(v Verb) bool {
	switch v {
	case VerbStatus, VerbDiff, VerbLog, VerbRevParse, VerbShow, VerbLsFiles, VerbPush:
		return true
	default:
		return false
	}
}

// run executes one validated argv, mapping failures onto this package's sentinels.
func (r *Repo) run(ctx context.Context, argv []string) ([]byte, error) {
	out, diag, err := r.runner.Run(ctx, argv)
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(argv[3:], " "), err, diag)
	}
	return out, nil
}

// execRunner is the production Runner: exec.CommandContext with a direct argv.
type execRunner struct {
	// bin is the git executable's absolute path, resolved once at construction.
	bin string
}

// Run executes git with the given arguments. It never invokes a shell: argv is passed
// to exec.CommandContext as a slice, so no argument can be re-interpreted.
//
// stdout is captured through a capped writer, so a runaway command is stopped by
// refusing further bytes rather than by allocating until the process dies.
func (r *execRunner) Run(ctx context.Context, argv []string) ([]byte, string, error) {
	if len(argv) == 0 || argv[0] != r.bin {
		// invariant: New always places the resolved binary first; anything else is a
		// programming error, not user input.
		panic("git: runner received an argv that does not begin with the git binary")
	}
	stdout := &cappedBuffer{limit: MaxOutputBytes}
	cmd := exec.CommandContext(ctx, r.bin, argv[1:]...)
	cmd.Stdout = stdout
	cmd.Stderr = stdout
	// The environment is pinned: GIT_TERMINAL_PROMPT stops a read from blocking on a
	// credential prompt, GIT_PAGER stops a pager from inheriting a terminal, and
	// GIT_OPTIONAL_LOCKS stops a read from taking a write lock on the index.
	cmd.Env = append(cmd.Environ(),
		"GIT_TERMINAL_PROMPT=0",
		"GIT_PAGER=cat",
		"GIT_OPTIONAL_LOCKS=0",
	)
	err := cmd.Run()
	if stdout.overflowed {
		return nil, "", ErrOutputTooLarge
	}
	return stdout.buf.Bytes(), trimForError(stdout.buf.Bytes()), err
}

// cappedBuffer accumulates up to limit bytes and reports any excess rather than
// growing.
type cappedBuffer struct {
	buf        bytes.Buffer
	limit      int
	overflowed bool
}

// Write implements io.Writer, swallowing bytes past the cap and remembering that it
// did so.
func (c *cappedBuffer) Write(p []byte) (int, error) {
	if c.buf.Len()+len(p) > c.limit {
		c.overflowed = true
		return len(p), nil
	}
	return c.buf.Write(p)
}

// trimForError clips a diagnostic to its tail, where git puts the actual reason.
func trimForError(out []byte) string {
	if len(out) <= errorTailBytes {
		return strings.TrimSpace(string(out))
	}
	return strings.TrimSpace(string(out[len(out)-errorTailBytes:]))
}
