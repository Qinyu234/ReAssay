package history

import (
	"errors"
	"fmt"
	"strings"
)

const (
	PredContentRead = "ContentRead"

	PredDirListing = "DirListing"

	PredGlobMatch = "GlobMatch"
)

const (
	OpCreate = "create"

	OpModify = "modify"

	OpDelete = "delete"

	OpRename = "rename"
)

const (
	globStar      = '*'
	globQuestion  = '?'
	pathSeparator = "/"

	maxPatternSegments = 64
)

type Predicate struct {
	Kind string `json:"kind"`
	Path string `json:"os_path"`

	Pattern string `json:"pattern,omitempty"`
}

type WriteOp struct {
	Path string `json:"os_path"`

	Op string `json:"op"`

	FromPath string `json:"from_os_path,omitempty"`

	Subtree []string `json:"subtree,omitempty"`
}

type TxnSet struct {
	ID string

	Reads []Predicate

	Writes []WriteOp
}

func (t TxnSet) AddReadConflictRange(p Predicate) TxnSet {
	out := t.clone()
	out.Reads = append(out.Reads, p)
	return out
}

func (t TxnSet) AddWriteConflictRange(w WriteOp) TxnSet {
	out := t.clone()
	out.Writes = append(out.Writes, w)
	return out
}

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

type Conflict struct {
	ReaderID string
	WriterID string

	Predicate Predicate

	Write WriteOp

	Reason string
}

type ErrWriteConflict struct {
	Conflicts []Conflict
}

func (e *ErrWriteConflict) Error() string {
	if len(e.Conflicts) == 0 {
		return "history: write conflict"
	}
	c := e.Conflicts[0]
	return fmt.Sprintf("history: write conflict: %s read (%s %s) invalidated by %s %s %s",
		c.ReaderID, c.Predicate.Kind, c.Predicate.Path, c.WriterID, c.Write.Op, c.Write.Path)
}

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

func Validate(txn TxnSet, writesSince []TxnSet) error {
	c := ConflictsWith(txn, writesSince)
	if len(c) == 0 {
		return nil
	}
	return &ErrWriteConflict{Conflicts: c}
}

var ErrInvalidWriteOp = errors.New("history: invalid write op")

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

func containsOrEquals(outer, inner string) bool {
	return outer == inner || isStrictAncestor(outer, inner)
}

func isNamespaceChange(op string) bool {
	switch op {
	case OpCreate, OpDelete, OpRename:
		return true
	case OpModify:
		return false
	}
	panic("history: unknown write op " + op)
}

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

	panic("history: unknown predicate kind " + p.Kind)
}

func touchedAncestor(p string, w WriteOp) bool {
	if w.Op != OpDelete && w.Op != OpRename {
		return false
	}
	target := w.Path
	if w.Op == OpRename {

		return isStrictAncestor(w.FromPath, p)
	}
	return isStrictAncestor(target, p)
}

func observedRootChanged(observed string, w WriteOp) bool {
	if w.Op == OpRename {
		return w.FromPath == observed
	}
	return w.Op == OpDelete && w.Path == observed
}

func sepPrefix(dir string) string {
	if strings.HasSuffix(dir, pathSeparator) {
		return dir
	}
	return dir + pathSeparator
}

func isStrictAncestor(dir, child string) bool {
	if dir == "" || dir == child {
		return false
	}
	return strings.HasPrefix(child, sepPrefix(dir))
}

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

func matchUnder(base, pattern, path string) bool {
	if pattern == "" {
		return path == base
	}
	var rel string
	switch path {
	case base:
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

func globMatch(pattern, path string) bool {
	if len(pattern) > maxPatternSegments*2 {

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

func globMatchSegment(pattern, seg string) bool {

	pi, si := 0, 0
	star, match := -1, 0
	for si < len(seg) {
		switch {
		case pi < len(pattern) && pattern[pi] == globStar:
			star, match = pi, si
			pi++
		case pi < len(pattern) && (pattern[pi] == globQuestion || pattern[pi] == seg[si]):
			pi++
			si++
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
