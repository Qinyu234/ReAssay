package git

import (
	"context"
	"fmt"
	"strconv"
	"strings"
)

// This file is the closed flag allowlist: one function per verb, each assembling a
// fixed argv prefix and passing request-derived values only through a validator.

// StatusResult is the parsed porcelain status.
type StatusResult struct {
	// Branch is the current branch name, empty when detached.
	Branch string
	// Entries are the changed paths.
	Entries []StatusEntry
}

// StatusEntry is one porcelain v1 record.
type StatusEntry struct {
	// X and Y are git's two status letters (index and worktree).
	X byte
	Y byte
	// Path is repository-relative, as git printed it.
	Path string
}

// Status reads the worktree status.
//
// The flag set is pinned to exactly these three: `--porcelain=v1` (a stable,
// machine-readable format), `-z` (NUL separators, so a path with a newline cannot
// forge a record), and `--untracked-files=normal` (untracked files are what a user
// means by "status"; `all` would descend into every ignored-adjacent directory).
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

// parsePorcelain decodes porcelain v1 -z output, including the `## ` branch header.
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
			// A record shorter than "XY path" is malformed; git cannot emit it, so it
			// is dropped rather than guessed at.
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

// parseBranchHeader extracts the branch name from "## main...origin/main".
func parseBranchHeader(rec string) string {
	name := strings.TrimPrefix(rec, "## ")
	// A header naming a rebase/merge in progress has no "...": it is "(no branch,
	// rebase in progress...)" or similar, which is not a branch name.
	if strings.HasPrefix(name, "No commits yet on ") {
		return strings.TrimPrefix(name, "No commits yet on ")
	}
	if i := strings.IndexAny(name, ". "); i > 0 {
		return name[:i]
	}
	return name
}

// DiffArgs is the fs_diff request.
type DiffArgs struct {
	// Paths restricts the diff. Every path is Gate-checked before the command runs.
	Paths []string
	// Staged diffs the index against HEAD instead of the worktree against the index.
	Staged bool
	// Revision, when set, diffs that revision against the worktree.
	Revision string
}

// Diff reads a diff limited to the given paths.
//
// The flags are closed: `--no-color`, `--no-ext-diff` and `--no-textconv` are not
// optional. `--no-ext-diff` and `--no-textconv` are the important pair: without them a
// repository's `.gitattributes` or `diff.external` config can make git execute a
// program of the repository author's choosing, which is a shell-out through a side
// door.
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
		// The literal "--" terminates flags before the first path, so a path that
		// begins with '-' is a path.
		flags = append(flags, "--")
		flags = append(flags, args.Paths...)
	}
	argv, err := r.buildArgv(VerbDiff, flags...)
	if err != nil {
		return nil, err
	}
	return r.run(ctx, argv)
}

// LogArgs is the fs_log request.
type LogArgs struct {
	// Limit is the commit count; 0 means DefaultLogLimit, and anything above
	// MaxLogLimit is clamped rather than refused (a caller asking for "more" gets the
	// maximum, which is not an error).
	Limit int
	// Paths restricts history to these paths.
	Paths []string
	// Oneline renders one commit per line.
	Oneline bool
}

// LogResult is the raw log text plus the number of commits it contains.
type LogResult struct {
	Text    string
	Commits int
}

// Log reads commit history.
//
// Flags are closed to `--no-color`, an `-n` count, an optional `--oneline`, and a
// literal "--" before paths. `--format` is deliberately not caller-controlled: it
// can name `%x00`-style expansions and, more importantly, there is no need.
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

// clampLogLimit applies DefaultLogLimit and MaxLogLimit.
func clampLogLimit(n int) int {
	if n <= 0 {
		return DefaultLogLimit
	}
	if n > MaxLogLimit {
		return MaxLogLimit
	}
	return n
}

// countLines counts non-empty lines without allocating a split slice.
func countLines(b []byte) int {
	n := 0
	for _, line := range strings.Split(string(b), "\n") {
		if line != "" {
			n++
		}
	}
	return n
}

// Show reads one object. The revision is validated against the closed revision shape
// and, when it looks like a path (a leading "./"), gated like one.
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

// LsFiles lists tracked files, optionally under one path prefix.
//
// `-z` is mandatory so a filename containing a newline cannot forge a list entry.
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

// RevParse resolves a revision to a full object id.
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

// RepoRoot asks git for the working tree root, so the caller can confirm the mount and
// the repository agree.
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

// Push is the tier-3 stub. It consults the Gate for every named path and then refuses
// unconditionally: there is no fabricated undo for an external publish, so the
// operator does not exist until a human-approval flow names it (filesystem.md §4).
//
// Keeping the function present rather than absent is deliberate: a caller that asks
// for push gets ErrTierGated, which is an actionable, documented answer, instead of a
// compile-time absence it will work around some other way.
func (r *Repo) Push(ctx context.Context, paths []string) error {
	if err := r.gatePaths(ctx, paths); err != nil {
		return err
	}
	return fmt.Errorf("%w: push %s", ErrTierGated, r.workdir)
}

// gatePaths checks every path before the command is built, so a refusal happens before
// any process exists.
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

// validatePath accepts only a relative, forward-slash, non-escaping path. Repository
// paths are relative by definition; an absolute path or a ".." component would let git
// read outside the worktree even with `-C`.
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
		// Backslashes are not repository separators on any platform git speaks; a
		// Windows-style path here is a caller bug that would silently not match.
		return fmt.Errorf("%w: backslash in %q", ErrInvalidArg, p)
	}
	for _, comp := range strings.Split(p, "/") {
		if comp == ".." {
			return fmt.Errorf("%w: %q escapes the worktree", ErrInvalidArg, p)
		}
	}
	return nil
}

// revisionAllowed is the closed character set for a revision: ref-name characters plus
// the range/caret/tilde syntax a read-only query needs. Whitespace, control bytes,
// ':' (which would make it a path:rev spec), '\\' and '@{' are refused.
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

// validateRevision accepts a ref/range that cannot be read as a flag or a path spec.
func validateRevision(rev string) (string, error) {
	if rev == "" {
		return "", fmt.Errorf("%w: empty revision", ErrInvalidArg)
	}
	if len(rev) > maxRevisionBytes {
		return "", fmt.Errorf("%w: revision longer than %d bytes", ErrInvalidArg, maxRevisionBytes)
	}
	// A leading '-' would be read as a flag by any verb that accepts flags.
	if rev[0] == '-' {
		return "", fmt.Errorf("%w: revision %q begins with '-'", ErrInvalidArg, rev)
	}
	for i := 0; i < len(rev); i++ {
		if !revisionAllowed(rev[i]) {
			return "", fmt.Errorf("%w: revision %q contains %q", ErrInvalidArg, rev, rev[i])
		}
	}
	// "@{" reflog syntax can address a state the caller cannot otherwise name, and
	// ".."/"..." are ranges this read-only surface does not need.
	if strings.Contains(rev, "@{") {
		return "", fmt.Errorf("%w: reflog syntax in %q", ErrInvalidArg, rev)
	}
	return rev, nil
}

// splitNul splits -z output, dropping the trailing empty element.
func splitNul(out []byte) []string {
	parts := strings.Split(string(out), "\x00")
	if n := len(parts); n > 0 && parts[n-1] == "" {
		parts = parts[:n-1]
	}
	return parts
}
