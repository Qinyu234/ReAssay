package git

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

type StatusResult struct {
	Branch string

	Entries []StatusEntry
}

type StatusEntry struct {
	X byte
	Y byte

	Path string
}

func (r *Repo) Status(ctx context.Context) (StatusResult, error) {
	argv, err := r.buildArgv(VerbStatus, "--porcelain=v1", "-z", "--untracked-files=normal", "--")
	if err != nil {
		return StatusResult{}, err
	}
	out, err := r.run(ctx, argv)
	if err != nil {
		return StatusResult{}, err
	}
	return parsePorcelain(out), nil
}

func parsePorcelain(out []byte) StatusResult {
	var res StatusResult
	records := strings.Split(string(out), "\x00")
	for _, rec := range records {
		if rec == "" {
			continue
		}
		if strings.HasPrefix(rec, "## ") {
			res.Branch = parseBranchHeader(rec)
			continue
		}
		if len(rec) < 4 {

			continue
		}
		res.Entries = append(res.Entries, StatusEntry{
			X:    rec[0],
			Y:    rec[1],
			Path: rec[3:],
		})
	}
	return res
}

func parseBranchHeader(rec string) string {
	name := strings.TrimPrefix(rec, "## ")

	if strings.HasPrefix(name, "No commits yet on ") {
		return strings.TrimPrefix(name, "No commits yet on ")
	}
	if i := strings.IndexAny(name, ". "); i > 0 {
		return name[:i]
	}
	return name
}

type DiffArgs struct {
	Paths []string

	Staged bool

	Revision string
}

func (r *Repo) Diff(ctx context.Context, args DiffArgs) ([]byte, error) {
	if err := r.gatePaths(ctx, args.Paths); err != nil {
		return nil, err
	}
	flags := []string{"--no-color", "--no-ext-diff", "--no-textconv"}
	if args.Staged {
		flags = append(flags, "--cached")
	}
	if args.Revision != "" {
		rev, err := validateRevision(args.Revision)
		if err != nil {
			return nil, err
		}
		flags = append(flags, rev)
	}
	if len(args.Paths) > 0 {

		flags = append(flags, "--")
		flags = append(flags, args.Paths...)
	}
	argv, err := r.buildArgv(VerbDiff, flags...)
	if err != nil {
		return nil, err
	}
	return r.run(ctx, argv)
}

type LogArgs struct {
	Limit int

	Paths []string

	Oneline bool
}

type LogResult struct {
	Text    string
	Commits int
}

func (r *Repo) Log(ctx context.Context, args LogArgs) (LogResult, error) {
	if err := r.gatePaths(ctx, args.Paths); err != nil {
		return LogResult{}, err
	}
	limit := clampLogLimit(args.Limit)
	flags := []string{"--no-color", "-n", strconv.Itoa(limit)}
	if args.Oneline {
		flags = append(flags, "--oneline")
	}
	if len(args.Paths) > 0 {
		flags = append(flags, "--")
		flags = append(flags, args.Paths...)
	}
	argv, err := r.buildArgv(VerbLog, flags...)
	if err != nil {
		return LogResult{}, err
	}
	out, err := r.run(ctx, argv)
	if err != nil {
		return LogResult{}, err
	}
	return LogResult{Text: string(out), Commits: countLines(out)}, nil
}

func clampLogLimit(n int) int {
	if n <= 0 {
		return DefaultLogLimit
	}
	if n > MaxLogLimit {
		return MaxLogLimit
	}
	return n
}

func countLines(b []byte) int {
	n := 0
	for _, line := range strings.Split(string(b), "\n") {
		if line != "" {
			n++
		}
	}
	return n
}

func (r *Repo) Show(ctx context.Context, revision string) ([]byte, error) {
	rev, err := validateRevision(revision)
	if err != nil {
		return nil, err
	}
	argv, err := r.buildArgv(VerbShow, "--no-color", "--no-ext-diff", "--no-textconv",
		"--format=fuller", "--", rev)
	if err != nil {
		return nil, err
	}
	return r.run(ctx, argv)
}

func (r *Repo) LsFiles(ctx context.Context, paths []string) ([]string, error) {
	if err := r.gatePaths(ctx, paths); err != nil {
		return nil, err
	}
	flags := []string{"-z"}
	if len(paths) > 0 {
		flags = append(flags, "--")
		flags = append(flags, paths...)
	}
	argv, err := r.buildArgv(VerbLsFiles, flags...)
	if err != nil {
		return nil, err
	}
	out, err := r.run(ctx, argv)
	if err != nil {
		return nil, err
	}
	return splitNul(out), nil
}

func (r *Repo) RevParse(ctx context.Context, revision string) (string, error) {
	rev, err := validateRevision(revision)
	if err != nil {
		return "", err
	}
	argv, err := r.buildArgv(VerbRevParse, "--verify", "--end-of-options", rev+"^{commit}")
	if err != nil {
		return "", err
	}
	out, err := r.run(ctx, argv)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (r *Repo) RepoRoot(ctx context.Context) (string, error) {
	argv, err := r.buildArgv(VerbRevParse, "--show-toplevel")
	if err != nil {
		return "", err
	}
	out, err := r.run(ctx, argv)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

func (r *Repo) Push(ctx context.Context, paths []string) error {
	if err := r.gatePaths(ctx, paths); err != nil {
		return err
	}
	return fmt.Errorf("%w: push %s", ErrTierGated, r.workdir)
}

func (r *Repo) gatePaths(ctx context.Context, paths []string) error {
	if len(paths) > maxPathCount {
		return fmt.Errorf("%w: %d paths exceeds %d", ErrInvalidArg, len(paths), maxPathCount)
	}
	for _, p := range paths {
		if err := validatePath(p); err != nil {
			return err
		}
		if err := r.gate.CheckRead(ctx, p); err != nil {
			return fmt.Errorf("git: gate refused %q: %w", p, err)
		}
	}
	return nil
}

func validatePath(p string) error {
	if p == "" {
		return fmt.Errorf("%w: empty path", ErrInvalidArg)
	}
	if len(p) > maxPathBytes {
		return fmt.Errorf("%w: path longer than %d bytes", ErrInvalidArg, maxPathBytes)
	}
	if strings.HasPrefix(p, "/") || strings.HasPrefix(p, "\\") {
		return fmt.Errorf("%w: absolute path %q", ErrInvalidArg, p)
	}
	if len(p) >= 2 && p[1] == ':' {
		return fmt.Errorf("%w: drive-letter path %q", ErrInvalidArg, p)
	}
	if strings.Contains(p, "\\") {

		return fmt.Errorf("%w: backslash in %q", ErrInvalidArg, p)
	}
	for _, comp := range strings.Split(p, "/") {
		if comp == ".." {
			return fmt.Errorf("%w: %q escapes the worktree", ErrInvalidArg, p)
		}
	}
	return nil
}

func revisionAllowed(c byte) bool {
	switch {
	case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z', c >= '0' && c <= '9':
		return true
	case strings.IndexByte("._/-~^@", c) >= 0:
		return true
	default:
		return false
	}
}

func validateRevision(rev string) (string, error) {
	if rev == "" {
		return "", fmt.Errorf("%w: empty revision", ErrInvalidArg)
	}
	if len(rev) > maxRevisionBytes {
		return "", fmt.Errorf("%w: revision longer than %d bytes", ErrInvalidArg, maxRevisionBytes)
	}

	if rev[0] == '-' {
		return "", fmt.Errorf("%w: revision %q begins with '-'", ErrInvalidArg, rev)
	}
	for i := 0; i < len(rev); i++ {
		if !revisionAllowed(rev[i]) {
			return "", fmt.Errorf("%w: revision %q contains %q", ErrInvalidArg, rev, rev[i])
		}
	}

	if strings.Contains(rev, "@{") {
		return "", fmt.Errorf("%w: reflog syntax in %q", ErrInvalidArg, rev)
	}
	return rev, nil
}

func splitNul(out []byte) []string {
	parts := strings.Split(string(out), "\x00")
	if n := len(parts); n > 0 && parts[n-1] == "" {
		parts = parts[:n-1]
	}
	return parts
}
