package git

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
)

type Verb string

const (
	VerbStatus Verb = "status"

	VerbDiff Verb = "diff"

	VerbLog Verb = "log"

	VerbRevParse Verb = "rev-parse"

	VerbShow Verb = "show"

	VerbLsFiles Verb = "ls-files"

	VerbPush Verb = "push"
)

type Tier uint8

const (
	Tier2 Tier = 2

	Tier3 Tier = 3
)

func (v Verb) Tier() Tier {
	if v == VerbPush {
		return Tier3
	}
	return Tier2
}

var (
	ErrVerbNotAllowed = errors.New("git: verb not in the allowlist")

	ErrInvalidArg = errors.New("git: invalid argument")

	ErrOutputTooLarge = errors.New("git: output exceeded the cap")

	ErrTierGated = errors.New("git: tier-3 verb requires human approval and is not implemented")
)

const (
	MaxOutputBytes = 4 << 20

	DefaultLogLimit = 50

	MaxLogLimit = 500

	maxRevisionBytes = 255

	maxPathBytes = 4096

	maxPathCount = 100

	errorTailBytes = 512
)

type Gate interface {
	CheckRead(ctx context.Context, path string) error
}

type Runner interface {
	Run(ctx context.Context, argv []string) (stdout []byte, diag string, err error)
}

type Repo struct {
	workdir string
	gate    Gate
	runner  Runner
	bin     string
}

type Options struct {
	GitBinary string

	Workdir string

	Gate Gate

	Runner Runner
}

func New(opts Options) (*Repo, error) {
	if opts.Workdir == "" {
		return nil, fmt.Errorf("git: empty workdir")
	}
	if opts.Gate == nil {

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

func (r *Repo) buildArgv(verb Verb, args ...string) ([]string, error) {
	if !allowedVerb(verb) {
		return nil, fmt.Errorf("%w: %q", ErrVerbNotAllowed, verb)
	}
	argv := make([]string, 0, len(args)+4)
	argv = append(argv, r.bin, "-C", r.workdir, string(verb))
	return append(argv, args...), nil
}

func allowedVerb(v Verb) bool {
	switch v {
	case VerbStatus, VerbDiff, VerbLog, VerbRevParse, VerbShow, VerbLsFiles, VerbPush:
		return true
	default:
		return false
	}
}

func (r *Repo) run(ctx context.Context, argv []string) ([]byte, error) {
	out, diag, err := r.runner.Run(ctx, argv)
	if err != nil {
		return nil, fmt.Errorf("git %s: %w: %s", strings.Join(argv[3:], " "), err, diag)
	}
	return out, nil
}

type execRunner struct {
	bin string
}

func (r *execRunner) Run(ctx context.Context, argv []string) ([]byte, string, error) {
	if len(argv) == 0 || argv[0] != r.bin {

		panic("git: runner received an argv that does not begin with the git binary")
	}
	stdout := &cappedBuffer{limit: MaxOutputBytes}
	cmd := exec.CommandContext(ctx, r.bin, argv[1:]...)
	cmd.Stdout = stdout
	cmd.Stderr = stdout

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

type cappedBuffer struct {
	buf        bytes.Buffer
	limit      int
	overflowed bool
}

func (c *cappedBuffer) Write(p []byte) (int, error) {
	if c.buf.Len()+len(p) > c.limit {
		c.overflowed = true
		return len(p), nil
	}
	return c.buf.Write(p)
}

func trimForError(out []byte) string {
	if len(out) <= errorTailBytes {
		return strings.TrimSpace(string(out))
	}
	return strings.TrimSpace(string(out[len(out)-errorTailBytes:]))
}
