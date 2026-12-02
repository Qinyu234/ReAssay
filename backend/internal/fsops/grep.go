package fsops

import (
	"bytes"
	"context"
	"os"
	"regexp"
	"regexp/syntax"
	"sort"
	"strings"
)

// GrepArgs is fs_grep.
//
// The flag set is closed and mirrors the allowlisted rg/grep profile in
// filesystem.md §2: no -f (pattern file), no --pre, no -z, no --encoding, no
// multiline. Any option whose effect is "read a file the caller named" would be a
// second gate bypass, so the set stops there.
type GrepArgs struct {
	// Path restricts the walk to one file or directory. Empty means the mount root,
	// the only operator permitted to express "whole mount".
	Path string `json:"path,omitempty"`
	// Pattern is a Go regexp (RE2). It is compiled before any I/O.
	Pattern string `json:"pattern"`
	// IgnoreCase applies (?i).
	IgnoreCase bool `json:"ignore_case,omitempty"`
	// Literal treats Pattern as a literal string.
	Literal bool `json:"literal,omitempty"`
	// MaxResults caps matches; 0 means GrepDefaultMaxResults.
	MaxResults int `json:"max_results,omitempty"`
	// MaxFileBytes caps a searched file's size; larger files are skipped.
	MaxFileBytes int64 `json:"max_file_bytes,omitempty"`
	// IncludeIgnored searches .gitignore-excluded paths too (rg --no-ignore).
	IncludeIgnored bool `json:"include_ignored,omitempty"`
}

// GrepMatch is one matching line.
type GrepMatch struct {
	Path string `json:"path"`
	Line int    `json:"line"`
	Text string `json:"text"`
	// Truncated is true when Text was clipped at GrepMaxLineBytes.
	Truncated bool `json:"truncated,omitempty"`
}

// GrepSkip is one reason a path contributed no matches.
type GrepSkip struct {
	Path   string `json:"path"`
	Reason string `json:"reason"`
}

// GrepResult is the fs_grep outcome.
type GrepResult struct {
	Matches []GrepMatch `json:"matches"`
	// FilesSearched and FilesSkipped make the walk auditable: a zero-match result
	// that searched nothing is a different fact from one that searched 900 files.
	FilesSearched int `json:"files_searched"`
	FilesSkipped  int `json:"files_skipped"`
	// Truncated is true when a limit stopped the walk early.
	Truncated bool       `json:"truncated"`
	Skipped   []GrepSkip `json:"skipped,omitempty"`
}

// CompileGrepPattern builds the matcher from args. It is exported so the fuzz target
// can exercise pattern handling without a filesystem.
func CompileGrepPattern(args GrepArgs) (*regexp.Regexp, error) {
	if args.Pattern == "" {
		return nil, newError(CodeInvalidArg, "empty pattern")
	}
	pat := args.Pattern
	if args.Literal {
		pat = regexp.QuoteMeta(pat)
	}
	if args.IgnoreCase {
		pat = "(?i)" + pat
	}
	re, err := regexp.Compile(pat)
	if err != nil {
		return nil, wrapErrorf(CodeInvalidArg, err, "invalid pattern").
			withDetail("pattern", args.Pattern)
	}
	return re, nil
}

// Grep searches for a pattern, honouring .gitignore.
//
// # The bespoke shape (research item 3)
//
// The verdict there is KEEP BESPOKE: our walker, then gate + taint commit, then an
// io.Reader, then a literal prefilter, then RE2 for the residue. A library cannot be
// used because every grep candidate that owns a walker also owns the read, and in
// ReAssay only the gateway owns the read. The structure below is that sentence made
// literal.
//
// # Why the walk is single-threaded
//
// Parallel descent would make .gitignore precedence depend on completion order (a deep
// directory's file could be absorbed before its parent's), which the matcher's
// "deepest wins" rule forbids. The walk is therefore a depth-first recursion that
// loads each directory's ignore file on entry. Research item 3 already accepts this:
// the measured gap to ripgrep is in the inner loop, not the walk.
//
// # Symlinks
//
// A link is never followed. Root confines resolution to the mount, but a link to a
// sibling inside the mount would still defeat .gitignore (an ignored name would be
// reachable by a second, non-ignored name) and could form a cycle.
func (o *Ops) Grep(ctx context.Context, args GrepArgs) (GrepResult, error) {
	re, err := CompileGrepPattern(args)
	if err != nil {
		return GrepResult{}, err
	}
	g := o.newGrepper(ctx, args, re)
	start := mountRoot
	if args.Path != "" {
		name, err := o.clean("grep", args.Path)
		if err != nil {
			return GrepResult{}, err
		}
		// invariant: gate precedes bytes. The start path is authorised here, before its
		// Lstat, so the walk never reads metadata for a refused name.
		if err := o.gateCheck(ctx, ActionRead, name); err != nil {
			return GrepResult{}, err
		}
		start = name
		fi, err := o.root.Lstat(name)
		if err != nil {
			if isNotExist(err) {
				return GrepResult{}, wrapErrorf(CodeNotFound, err, "grep %q: no such path", name).
					withDetail("path", name)
			}
			return GrepResult{}, ioError("lstat", name, err)
		}
		if !fi.IsDir() {
			if err := g.loadIgnoreChain(name); err != nil {
				return GrepResult{}, err
			}
			g.readAndMatch(name, fi)
			return g.result(), nil
		}
	}
	if err := g.walk(start); err != nil {
		return GrepResult{}, err
	}
	return g.result(), nil
}

// newGrepper builds per-walk state with the caller's caps resolved.
func (o *Ops) newGrepper(ctx context.Context, args GrepArgs, re *regexp.Regexp) *grepper {
	maxResults := args.MaxResults
	if maxResults <= 0 {
		maxResults = GrepDefaultMaxResults
	}
	if maxResults > GrepMaxResults {
		maxResults = GrepMaxResults
	}
	maxFile := args.MaxFileBytes
	if maxFile <= 0 {
		maxFile = GrepMaxFileBytes
	}
	ignore := IgnoreMatcher(NopMatcher{})
	if !args.IncludeIgnored {
		ignore = NewTreeMatcher(IgnoreOptions{Fold: o.fold, Loader: o})
	}
	return &grepper{
		ops:        o,
		ctx:        ctx,
		re:         re,
		literal:    requiredLiteral(re),
		ignore:     ignore,
		maxResults: maxResults,
		maxFile:    maxFile,
	}
}

// grepper holds one walk's state.
type grepper struct {
	ops     *Ops
	ctx     context.Context
	re      *regexp.Regexp
	literal string
	ignore  IgnoreMatcher

	maxResults int
	maxFile    int64

	matches   []GrepMatch
	skipped   []GrepSkip
	searched  int
	skips     int
	files     int
	truncated bool
}

func (g *grepper) result() GrepResult {
	return GrepResult{
		Matches:       g.matches,
		FilesSearched: g.searched,
		FilesSkipped:  g.skips,
		Truncated:     g.truncated,
		Skipped:       g.skipped,
	}
}

// stop reports whether the walk should stop early.
func (g *grepper) stop() bool {
	return g.truncated || len(g.matches) >= g.maxResults
}

// walk descends from rel depth-first, loading ignore files on entry so a deeper file is
// absorbed before any of its children are visited. rel is "." for the mount root: that is
// the only name Root accepts for the root itself, and it is a constant rather than caller
// input.
//
// invariant: gate precedes bytes. Each directory is authorised before it is listed, so a
// walk cannot enumerate a directory the Gate would refuse, and the log shows one
// CheckRead per directory plus one per file.
func (g *grepper) walk(rel string) error {
	if err := g.ctx.Err(); err != nil {
		return newError(CodeCanceled, "operation cancelled")
	}
	if g.stop() {
		return nil
	}
	if err := g.ops.gateCheck(g.ctx, ActionRead, rel); err != nil {
		return err
	}
	if lm, ok := g.ignore.(LoaderMatcher); ok {
		// Loading is not gated here: IgnoreLines gates the read itself. Failing to
		// load is fatal, because a partially applied ignore set would report paths
		// the caller asked to exclude.
		if err := lm.LoadDir(dirOf(rel)); err != nil {
			return err
		}
	}
	ents, err := g.ops.root.ReadDir(rel)
	if err != nil {
		if rel == mountRoot {
			return ioError("read_dir", mountRoot, err)
		}
		g.skip(dirOf(rel), "unreadable directory")
		return nil
	}
	sort.Slice(ents, func(i, j int) bool { return ents[i].Name() < ents[j].Name() })
	for _, e := range ents {
		if g.stop() {
			return nil
		}
		if err := g.visit(dirOf(rel), e); err != nil {
			return err
		}
	}
	return nil
}

// mountRoot is the name Root uses for the mount itself.
const mountRoot = "."

// dirOf maps a walk position to the mount-relative directory name the ignore matcher
// uses, where the root is "".
func dirOf(rel string) string {
	if rel == mountRoot {
		return ""
	}
	return rel
}

// visit handles one directory entry.
func (g *grepper) visit(rel string, e os.DirEntry) error {
	child := joinName(rel, e.Name())
	if g.ignore.Match(child, e.IsDir()) {
		return nil
	}
	if e.Type()&os.ModeSymlink != 0 {
		g.skip(child, "symlink not followed")
		return nil
	}
	if e.IsDir() {
		return g.walk(child)
	}
	g.files++
	if g.files > GrepMaxFiles {
		g.truncated = true
		g.skip(child, "file limit reached")
		return nil
	}
	g.searchOne(child)
	return nil
}

// searchOne authorises, then stats, then searches one file.
//
// invariant: gate precedes every Root call, including the metadata stat. A post-gate
// stat would leak existence and size of a path the Gate refused, so the authorization
// comes first and the same authorization covers the content read -- one CheckRead per
// file, which is what authority.md's per-read commit expects.
func (g *grepper) searchOne(name string) {
	if err := g.ops.gateCheck(g.ctx, ActionRead, name); err != nil {
		g.skip(name, "gate refused")
		return
	}
	info, err := g.ops.root.Stat(name)
	if err != nil {
		g.skip(name, "unreadable metadata")
		return
	}
	if info.IsDir() {
		return
	}
	if info.Size() > g.maxFile {
		g.skip(name, "file too large")
		return
	}
	g.readAndMatch(name, info)
}

// loadIgnoreChain loads the ignore files of every ancestor of a single-file start
// path, so searching one deep file honours the rules above it.
func (g *grepper) loadIgnoreChain(name string) error {
	lm, ok := g.ignore.(LoaderMatcher)
	if !ok {
		return nil
	}
	if err := lm.LoadDir(""); err != nil {
		return err
	}
	for _, d := range walkDirs(name) {
		if err := lm.LoadDir(d); err != nil {
			return err
		}
	}
	return nil
}

// readAndMatch reads and matches one file whose authorization already succeeded.
//
// Callers must have authorised name already: this is the second half of searchOne, split
// so the single CheckRead per file is visible and there is no second authorization path.
func (g *grepper) readAndMatch(name string, info os.FileInfo) {
	if info.Size() > g.maxFile {
		g.skip(name, "file too large")
		return
	}
	f, err := g.ops.root.Open(name)
	if err != nil {
		g.skip(name, "open failed")
		return
	}
	defer f.Close()
	data, truncated, err := readCapped(f, g.maxFile)
	if err != nil {
		g.skip(name, "read failed")
		return
	}
	if truncated {
		g.skip(name, "file too large")
		return
	}
	if isBinary(data) {
		g.skip(name, "binary")
		return
	}
	g.searched++
	g.matchData(name, data)
}

// isBinary sniffs for a NUL byte in the first GrepBinarySniffBytes, the rule research
// item 3 adopts from ripgrep ("\x00 in the first buffer").
func isBinary(data []byte) bool {
	n := min(len(data), GrepBinarySniffBytes)
	return bytes.IndexByte(data[:n], 0) >= 0
}

// matchData reports matching lines, applying the required-literal prefilter before
// the regexp when one exists.
func (g *grepper) matchData(name string, data []byte) {
	lineNo := 0
	for len(data) > 0 {
		if g.stop() {
			return
		}
		lineNo++
		var line []byte
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			line, data = data[:i], data[i+1:]
		} else {
			line, data = data, nil
		}
		line = bytes.TrimSuffix(line, crByte)
		if g.literal != "" && !bytes.Contains(line, []byte(g.literal)) {
			continue
		}
		if !g.re.Match(line) {
			continue
		}
		g.addMatch(name, lineNo, line)
	}
}

// crByte is the carriage return trimmed from a CRLF line before matching.
var crByte = []byte{'\r'}

// addMatch records one match, clipping an over-long line.
func (g *grepper) addMatch(name string, lineNo int, line []byte) {
	text := string(line)
	clipped := false
	if len(text) > GrepMaxLineBytes {
		// ToValidUTF8 drops a sequence split at the clip point, so the transcript
		// never receives an invalid string.
		text = strings.ToValidUTF8(text[:GrepMaxLineBytes], "")
		clipped = true
	}
	g.matches = append(g.matches, GrepMatch{
		Path:      name,
		Line:      lineNo,
		Text:      text,
		Truncated: clipped,
	})
	if len(g.matches) >= g.maxResults {
		g.truncated = true
	}
}

// skip records a skip, bounded so a tree of binaries cannot grow the result without
// bound. The counter is unbounded; only the reported list is capped.
func (g *grepper) skip(name, reason string) {
	g.skips++
	if len(g.skipped) >= GrepMaxReportedSkips {
		return
	}
	g.skipped = append(g.skipped, GrepSkip{Path: name, Reason: reason})
}

// requiredLiteral extracts a literal every match must contain, or "" for none.
//
// This is the prefilter half of research item 3's recommendation. It reads the simplified
// regexp tree and takes the literal prefix of the top-level concatenation.
//
// A wrong prefilter would silently drop matches, so every case where a literal run is not
// provably required returns "" -- in particular a fold-case literal, because (?i) means the
// matched bytes need not equal the literal's own bytes.
func requiredLiteral(re *regexp.Regexp) string {
	if re == nil {
		return ""
	}
	tree, err := syntax.Parse(re.String(), syntax.Perl)
	if err != nil {
		return ""
	}
	tree = tree.Simplify()
	if tree.Op == syntax.OpLiteral {
		if tree.Flags&syntax.FoldCase != 0 {
			return ""
		}
		return string(tree.Rune)
	}
	if tree.Op != syntax.OpConcat || len(tree.Sub) == 0 {
		return ""
	}
	var b strings.Builder
	for _, sub := range tree.Sub {
		if sub.Op != syntax.OpLiteral || sub.Flags&syntax.FoldCase != 0 {
			break
		}
		b.WriteString(string(sub.Rune))
	}
	return b.String()
}
