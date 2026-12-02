package eh

import (
	"errors"
	"fmt"
	"strings"
)

// Path predicate kinds. They are the typed ReadSet of concurrency.md §3 and map
// 1:1 onto staged_reads.predicates_json's `kind` values.
const (
	// PredContentRead is a read of one file's bytes. It conflicts with any write
	// to that path and with an ancestor-directory move or delete.
	PredContentRead = "ContentRead"
	// PredDirListing is a directory listing. It conflicts ONLY with a direct
	// child create/delete/rename or an ancestor move/delete — never with a
	// content-only edit of a sibling, which is what prevents a root `ls` from
	// livelocking every writer (concurrency.md §3).
	PredDirListing = "DirListing"
	// PredGlobMatch is a pattern expansion under a base directory. It conflicts
	// with path create/delete/rename matching the pattern, and with an ancestor
	// move/delete.
	PredGlobMatch = "GlobMatch"
)

// Write kinds recorded in tx_log.write_set_json.
const (
	// OpCreate records a newly created path (file or directory).
	OpCreate = "create"
	// OpModify records a content or mode change at an existing path.
	OpModify = "modify"
	// OpDelete records a removal.
	OpDelete = "delete"
	// OpRename records a move; Write.Path is the destination.
	OpRename = "rename"
)

// Wildcard tokens a path pattern may contain. They are deliberately the two
// filesystem.md supports for bounded globs; anything richer belongs to the
// pattern matcher in fsops, not to the conflict matrix.
const (
	globStar      = '*'
	globQuestion  = '?'
	pathSeparator = "/"
	// maxPatternSegments bounds a compiled pattern so a hostile pattern cannot
	// make a conflict check exponential.
	maxPatternSegments = 64
)

// Predicate is one typed ReadSet entry.
//
// invariant: Path is a canonical OS path (no trailing slash, no ".", no "..",
// no empty segments). Securepath establishes that upstream; the validator
// panics rather than re-checking, per the style guide's fail-fast rule.
type Predicate struct {
	Kind string `json:"kind"`
	Path string `json:"os_path"`
	// Pattern is set only for PredGlobMatch and is relative to Path's
	// directory tree.
	Pattern string `json:"pattern,omitempty"`
}

// WriteOp is one entry of a transaction's WriteSet.
type WriteOp struct {
	// Path is the canonical OS path the transaction touched.
	Path string `json:"os_path"`
	// Op is one of the Op* constants.
	Op string `json:"op"`
	// FromPath is the source path of a rename; empty otherwise.
	FromPath string `json:"from_os_path,omitempty"`
	// Subtree lists the paths that moved or vanished with a directory delete or
	// rename, so a glob expansion that matched one of them is invalidated. The
	// producer knows these concretely (fs_rm_r and fs_mv enumerate what they
	// touched), which is why the conflict check does not have to guess by
	// treating every possible descendant as affected.
	Subtree []string `json:"subtree,omitempty"`
}

// TxnSet is one transaction's declared access set, in the FoundationDB shape:
// read conflict ranges and write conflict ranges are declared up front, without
// performing the reads (research/storage_history.md item 5 finding 4).
type TxnSet struct {
	// ID identifies the transaction in conflict reports.
	ID string
	// Reads are the declared read conflict ranges.
	Reads []Predicate
	// Writes are the declared write conflict ranges.
	Writes []WriteOp
}

// AddReadConflictRange declares a read predicate on t, returning the new set.
//
// Value semantics: the receiver is not modified, so a caller can derive
// variants of a set without aliasing surprises. This mirrors FDB's
// AddReadConflictRange but without the hidden mutation.
func (t TxnSet) AddReadConflictRange(p Predicate) TxnSet {
	out := t.clone()
	out.Reads = append(out.Reads, p)
	return out
}

// AddWriteConflictRange declares a write on t, returning the new set.
func (t TxnSet) AddWriteConflictRange(w WriteOp) TxnSet {
	out := t.clone()
	out.Writes = append(out.Writes, w)
	return out
}

// clone copies the slices so the value-semantics helpers cannot alias.
func (t TxnSet) clone() TxnSet {
	out := TxnSet{ID: t.ID}
	if len(t.Reads) > 0 {
		out.Reads = append(make([]Predicate, 0, len(t.Reads)+1), t.Reads...)
	}
	if len(t.Writes) > 0 {
		out.Writes = append(make([]WriteOp, 0, len(t.Writes)+1), t.Writes...)
	}
	return out
}

// Conflict is one rw-antidependency: a reader whose predicate was invalidated
// by a writer.
type Conflict struct {
	// ReaderID and WriterID name the two transactions.
	ReaderID string
	WriterID string
	// Predicate is the read range that was invalidated.
	Predicate Predicate
	// Write is the write that invalidated it.
	Write WriteOp
	// Reason is a short machine-stable explanation, for the
	// conflict.scoped_halt span event's attributes.
	Reason string
}

// ErrWriteConflict reports a failed OCC validation.
type ErrWriteConflict struct {
	// Conflicts lists every antidependency found, in a deterministic order.
	Conflicts []Conflict
}

// Error summarises the conflict count and the first conflict.
func (e *ErrWriteConflict) Error() string {
	if len(e.Conflicts) == 0 {
		return "eh: write conflict"
	}
	c := e.Conflicts[0]
	return fmt.Sprintf("eh: write conflict: %s read (%s %s) invalidated by %s %s %s",
		c.ReaderID, c.Predicate.Kind, c.Predicate.Path, c.WriterID, c.Write.Op, c.Write.Path)
}

// ConflictsWith returns the antidependencies between a reader set and the set
// of writes committed since the reader's base snapshot.
//
// This is the Phase-2 check of concurrency.md §3:
//
//	(ReadSet ∪ WriteSet) ∩ WritesSince = ∅
//
// with the read half expressed as typed predicates. The result is deterministic
// (read-major, then write order) so a conflict report is reproducible and a
// test can assert the exact slice, not just its length.
func ConflictsWith(reader TxnSet, writers []TxnSet) []Conflict {
	var out []Conflict
	for _, rp := range reader.Reads {
		for _, w := range writers {
			for _, op := range w.Writes {
				if reason := conflicts(rp, op); reason != "" {
					out = append(out, Conflict{
						ReaderID:  reader.ID,
						WriterID:  w.ID,
						Predicate: rp,
						Write:     op,
						Reason:    reason,
					})
				}
			}
		}
	}
	return out
}

// Validate performs the full two-phase check for a transaction against the
// writes that landed on its branch since its base snapshot.
func Validate(txn TxnSet, writesSince []TxnSet) error {
	c := ConflictsWith(txn, writesSince)
	if len(c) == 0 {
		return nil
	}
	return &ErrWriteConflict{Conflicts: c}
}

// ErrInvalidWriteOp reports a WriteSet entry the matrix cannot interpret.
var ErrInvalidWriteOp = errors.New("eh: invalid write op")

// ValidateWriteOp checks one WriteSet entry at the boundary.
//
// filesystem.md §2 pins that fs_mv rewrites the POSIX edge cases before the
// transaction is committed ("dst dir -> dst/<base>", "dst file -> [fs_rm(dst),
// fs_mv(src, dst)]"). A rename therefore always arrives as a concrete
// source -> concrete destination pair. A destination that equals or contains its
// own source has no such rewrite and would make the conflict matrix
// unanswerable (is "/" being replaced, or merged into?), so it is rejected here
// rather than guessed at inside the matrix.
func ValidateWriteOp(w WriteOp) error {
	if w.Path == "" {
		return fmt.Errorf("%w: empty path", ErrInvalidWriteOp)
	}
	switch w.Op {
	case OpCreate, OpModify, OpDelete:
		if w.FromPath != "" {
			return fmt.Errorf("%w: op %s carries a source path", ErrInvalidWriteOp, w.Op)
		}
		return nil
	case OpRename:
		if w.FromPath == "" {
			return fmt.Errorf("%w: rename without a source path", ErrInvalidWriteOp)
		}
		if w.FromPath == w.Path {
			return fmt.Errorf("%w: rename source equals destination %q", ErrInvalidWriteOp, w.Path)
		}
		if containsOrEquals(w.Path, w.FromPath) {
			return fmt.Errorf("%w: rename destination %q contains its source %q", ErrInvalidWriteOp, w.Path, w.FromPath)
		}
		return nil
	}
	return fmt.Errorf("%w: unknown op %q", ErrInvalidWriteOp, w.Op)
}

// containsOrEquals reports whether outer is inner or an ancestor of it.
func containsOrEquals(outer, inner string) bool {
	return outer == inner || isStrictAncestor(outer, inner)
}

// isNamespaceChange reports whether w alters the set of names in a directory.
//
// This distinction is the whole point of the DirListing predicate: a
// content-only edit leaves every listing identical, and treating it as a
// conflict would livelock every writer behind any open `ls`
// (concurrency.md §3). Only create, delete and rename change names.
func isNamespaceChange(op string) bool {
	switch op {
	case OpCreate, OpDelete, OpRename:
		return true
	case OpModify:
		return false
	}
	panic("eh: unknown write op " + op)
}

// conflicts returns a non-empty reason when predicate p is invalidated by
// write w, and "" otherwise.
//
// The matrix (concurrency.md §3):
//
//	                content write   create   delete   rename(away)  ancestor dir move/delete
//	ContentRead(p)   p == w.path    p == w   p == w   p was src     p inside moved dir
//	DirListing(d)    never          direct   direct   direct child  p inside moved dir
//	GlobMatch(p,d)   never          match    match    match         p inside moved dir
//
// A create on a path the transaction read as ABSENT is the negative-absence read
// storage_history.md item 5 calls out as the thing every homegrown OCC gets
// wrong: the absence is recorded as a ContentRead, so a later create conflicts.
func conflicts(p Predicate, w WriteOp) string {
	if touchedAncestor(p.Path, w) {
		return "ancestor directory moved or deleted"
	}

	switch p.Kind {
	case PredContentRead:
		if w.Op == OpRename && w.FromPath == p.Path {
			return "path renamed away"
		}
		if p.Path == w.Path {
			return "read path written"
		}
		return ""

	case PredDirListing:
		if !isNamespaceChange(w.Op) {
			return ""
		}
		if observedRootChanged(p.Path, w) {
			return "the listed directory itself was deleted or moved"
		}
		if w.Op == OpRename && isDirectChild(p.Path, w.FromPath) {
			return "direct child renamed away"
		}
		if isDirectChild(p.Path, w.Path) {
			return "direct child created, deleted or renamed in"
		}
		// A descendant that vanished with its subtree changes the listing of
		// whichever directory was its immediate parent.
		for _, sub := range w.Subtree {
			if isDirectChild(p.Path, sub) {
				return "direct child vanished with its subtree"
			}
		}
		return ""

	case PredGlobMatch:
		if !isNamespaceChange(w.Op) {
			return ""
		}
		if observedRootChanged(p.Path, w) {
			return "the glob base directory itself was deleted or moved"
		}
		if w.Op == OpRename && matchUnder(p.Path, p.Pattern, w.FromPath) {
			return "path renamed out of a glob expansion"
		}
		if matchUnder(p.Path, p.Pattern, w.Path) {
			return "path matching a glob expansion changed"
		}
		for _, sub := range w.Subtree {
			if matchUnder(p.Path, p.Pattern, sub) {
				return "a matching path moved or vanished with its subtree"
			}
		}
		return ""
	}
	// An unknown predicate kind is an internal invariant breach: the gateway
	// only ever constructs the three kinds above.
	panic("eh: unknown predicate kind " + p.Kind)
}

// touchedAncestor reports whether w moved or deleted a directory that contains
// p's path.
//
// This is the rule that makes every predicate conflict with an ancestor
// directory move/delete (concurrency.md §3). It deliberately does NOT fire for a
// write to an ancestor *file*, which cannot exist in a valid tree.
func touchedAncestor(p string, w WriteOp) bool {
	if w.Op != OpDelete && w.Op != OpRename {
		return false
	}
	target := w.Path
	if w.Op == OpRename {
		// A rename relocates its source subtree: the ancestor that matters is
		// whichever end contains p.
		if isStrictAncestor(w.FromPath, p) {
			return true
		}
		return false
	}
	return isStrictAncestor(target, p)
}

// observedRootChanged reports whether w deleted or moved the very directory an
// observation is anchored on.
//
// A DirListing("/r") or GlobMatch("/r", ...) is an observation of /r's contents;
// deleting or relocating /r destroys the thing observed. `isStrictAncestor` does
// not cover this case, because it deliberately excludes equality — the
// distinction between "a parent moved" and "the subject itself moved" is exactly
// what that strictness is for.
func observedRootChanged(observed string, w WriteOp) bool {
	if w.Op == OpRename {
		return w.FromPath == observed
	}
	return w.Op == OpDelete && w.Path == observed
}

// sepPrefix returns dir with exactly one trailing separator, so containment
// tests can compare against a segment boundary instead of a bare string prefix.
//
// The root case matters: os paths are absolute, so a predicate may legitimately
// name "/", in which case every path is a descendant and "/" is already its own
// prefix.
func sepPrefix(dir string) string {
	if strings.HasSuffix(dir, pathSeparator) {
		return dir
	}
	return dir + pathSeparator
}

// isStrictAncestor reports whether dir is a strict segment-prefix of child.
//
// Segment-boundary containment, never a bare string prefix: "/repo/src2" must
// not be treated as inside "/repo/src" (authority.md's containment rule).
func isStrictAncestor(dir, child string) bool {
	if dir == "" || dir == child {
		return false
	}
	return strings.HasPrefix(child, sepPrefix(dir))
}

// isDirectChild reports whether child sits immediately under parent.
func isDirectChild(parent, child string) bool {
	if parent == "" || child == "" || parent == child {
		return false
	}
	rest, ok := strings.CutPrefix(child, sepPrefix(parent))
	if !ok {
		return false
	}
	return rest != "" && !strings.Contains(rest, pathSeparator)
}

// matchUnder reports whether path equals base, sits under base, and matches
// pattern.
//
// Containment uses sepPrefix so a base of "/" (a glob anchored at the root)
// works: the naive base+"/" form would build "//" and match nothing.
func matchUnder(base, pattern, path string) bool {
	if pattern == "" {
		return path == base
	}
	var rel string
	switch {
	case path == base:
		rel = "."
	default:
		rest, ok := strings.CutPrefix(path, sepPrefix(base))
		if !ok {
			return false
		}
		rel = rest
	}
	return globMatch(pattern, rel)
}

// globMatch matches a bounded glob ("*", "?", literals) against a path.
//
// "*" matches within one segment, "**" across segments, "?" matches one
// non-separator character. This is the subset filesystem.md §3 allows; it is
// implemented here rather than shared with fsops because the OCC matrix must
// not depend on the matcher used for actual expansion — if they disagree, the
// disagreement is a correctness bug in the conflict check.
func globMatch(pattern, path string) bool {
	if len(pattern) > maxPatternSegments*2 {
		// A pathological pattern is not a match; refusing to evaluate it keeps
		// the conflict check linear.
		return false
	}
	return globMatchSegments(strings.Split(pattern, pathSeparator), strings.Split(path, pathSeparator))
}

func globMatchSegments(pat, segs []string) bool {
	if len(pat) == 0 {
		return len(segs) == 0
	}
	head := pat[0]
	if head == "**" {
		// Try every split, including zero segments.
		for i := 0; i <= len(segs); i++ {
			if globMatchSegments(pat[1:], segs[i:]) {
				return true
			}
		}
		return false
	}
	if len(segs) == 0 {
		return false
	}
	if !globMatchSegment(head, segs[0]) {
		return false
	}
	return globMatchSegments(pat[1:], segs[1:])
}

// globMatchSegment matches one path segment against one pattern segment.
func globMatchSegment(pattern, seg string) bool {
	// Iterative backtracking: O(len(pattern)*len(seg)) worst case, no recursion
	// depth risk.
	pi, si := 0, 0
	star, match := -1, 0
	for si < len(seg) {
		switch {
		case pi < len(pattern) && (pattern[pi] == globQuestion || pattern[pi] == seg[si]):
			pi++
			si++
		case pi < len(pattern) && pattern[pi] == globStar:
			star, match = pi, si
			pi++
		case star >= 0:
			pi = star + 1
			match++
			si = match
		default:
			return false
		}
	}
	for pi < len(pattern) && pattern[pi] == globStar {
		pi++
	}
	return pi == len(pattern)
}
