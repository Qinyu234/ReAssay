package cas

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Canonical Git tree modes. A tree entry is either a directory, a regular
// file, or an executable file; the schema models no other kind
// (filesystem.md confines the exposed surface to files and directories).
const (
	// ModeTree is the canonical directory mode, spelled "40000" in Git bytes.
	ModeTree uint32 = 0o40000
	// ModeFile is the canonical regular-file mode.
	ModeFile uint32 = 0o100644
	// ModeExecFile is the canonical executable-file mode.
	ModeExecFile uint32 = 0o100755
)

const (
	// maxModeDigits bounds the octal mode field. "100644" and "100755" are six
	// digits, "40000" is five; anything longer is not a canonical mode.
	maxModeDigits = 6
	// digestLen is the raw digest width carried per entry in Git tree bytes.
	digestLen = 32
	// entryOverheadBytes is the per-entry fixed cost used for buffer sizing:
	// one space, one NUL, and the digest.
	entryOverheadBytes = 2 + digestLen
	// utf8RuneSelf is the first non-ASCII code point.
	utf8RuneSelf = 0x20
)

// Kind distinguishes the two entry kinds a workspace snapshot can contain.
//
// Symlinks and submodules are deliberately absent: fsck_tree's
// symlink-disguised-metadata rules exist precisely because mixing them into a
// path model is unsafe, and nothing in the schema can represent either.
type Kind uint8

const (
	// KindFile is a regular file (mode 100644 or 100755).
	KindFile Kind = iota
	// KindDir is a directory subtree (mode 40000).
	KindDir
)

// String renders the kind as it appears in entries_json.
func (k Kind) String() string {
	if k == KindDir {
		return "dir"
	}
	return "file"
}

// Entry is one tree entry: a single path segment pointing at either a blob
// digest (KindFile) or a subtree digest (KindDir).
type Entry struct {
	// Name is one path segment. It never contains '/' or NUL and is valid
	// UTF-8; both are enforced by validateName at every parse boundary.
	Name string
	// Kind selects file vs directory.
	Kind Kind
	// Exec is meaningful only for files; it selects mode 100755 over 100644.
	Exec bool
	// Hash is the blob digest for KindFile and the tree digest for KindDir.
	Hash Hash
}

// SortKey is the string Git compares entries by: directory names sort as if
// they had a trailing slash (go-git's treeEntrySortName, pinned by
// schema_and_contracts.md §1.2).
//
// This single choice is what makes a directory named "foo" sort *between*
// "foo.txt" and "foo0": '.' is 0x2E, '/' is 0x2F, '0' is 0x30. A naive name
// sort puts "foo" first and can never reproduce a Git tree OID.
//
// SortKey is injective over valid names, because a valid name never ends in
// '/' — so the induced order is total and unique.
func (e Entry) SortKey() string {
	if e.Kind == KindDir {
		return e.Name + "/"
	}
	return e.Name
}

// Mode returns the canonical Git mode for the entry.
func (e Entry) Mode() uint32 {
	if e.Kind == KindDir {
		return ModeTree
	}
	if e.Exec {
		return ModeExecFile
	}
	return ModeFile
}

// Tree is an immutable, canonically ordered directory listing.
//
// invariant: Entries is sorted by SortKey and holds no duplicate name. Every
// constructor (NewTree, ParseTreeBytes, ParseEntriesJSON) establishes it, so
// Bytes and Hash are pure functions of logical content: any permutation of the
// same entry set yields identical bytes and therefore one object id.
//
// The zero Tree is the empty tree.
type Tree struct {
	Entries []Entry
}

// NewTree builds a canonical tree from any entry order.
//
// A duplicate name is resolved last-wins rather than both-kept: two entries
// with one name would make the encoding non-injective, and a caller that
// passes both is better served by a deterministic winner than by an
// unparseable tree.
func NewTree(entries ...Entry) Tree {
	if len(entries) == 0 {
		return Tree{}
	}
	byName := make(map[string]Entry, len(entries))
	for _, e := range entries {
		byName[e.Name] = e
	}
	out := make([]Entry, 0, len(byName))
	for _, e := range byName {
		out = append(out, e)
	}
	sortEntries(out)
	return Tree{Entries: out}
}

// sortEntries sorts in place by SortKey.
func sortEntries(entries []Entry) {
	// sort.Slice is not stable, but SortKey is unique per tree, so stability is
	// irrelevant: no two entries can compare equal.
	sortSlice(entries, func(a, b Entry) bool { return a.SortKey() < b.SortKey() })
}

// OrderedNames returns the entry names in canonical order, without the
// injected sort slash, for display and wire shapes.
func (t Tree) OrderedNames() []string {
	out := make([]string, len(t.Entries))
	for i, e := range t.Entries {
		out[i] = e.Name
	}
	return out
}

// Equal reports whether two trees have identical canonical content.
func (t Tree) Equal(o Tree) bool {
	if len(t.Entries) != len(o.Entries) {
		return false
	}
	for i := range t.Entries {
		if t.Entries[i] != o.Entries[i] {
			return false
		}
	}
	return true
}

// Lookup returns the entry with the given name.
func (t Tree) Lookup(name string) (Entry, bool) {
	for _, e := range t.Entries {
		if e.Name == name {
			return e, true
		}
	}
	return Entry{}, false
}

// Bytes serializes the tree exactly as Git does: for each entry in canonical
// order, "<mode> <name>\x00<raw 32-byte digest>".
//
// The mode spelling matters: Git writes "40000" for directories, never
// "040000". The padded form is a different byte string and therefore a
// different object id, so appendMode never pads.
//
// Panics if the entries are not in canonical order, because that is a breach
// of the type's invariant (a bug in this package, not bad input).
func (t Tree) Bytes() []byte {
	mustBeCanonical(t)

	size := 0
	for _, e := range t.Entries {
		size += len(e.Name) + len(e.SortKey()) - len(e.Name) + entryOverheadBytes
	}
	buf := make([]byte, 0, size)
	for _, e := range t.Entries {
		buf = appendMode(buf, e.Mode())
		buf = append(buf, ' ')
		buf = append(buf, e.Name...)
		buf = append(buf, 0)
		buf = append(buf, e.Hash[:]...)
	}
	return buf
}

// Hash returns the tree's object id: SHA-256 over the Git object header
// ("tree <len>\x00") followed by the canonical body.
//
// This is the same construction Git uses in a SHA-256 repository, which is what
// lets the deferred go-git adapter (storer.go) produce byte-identical trees.
func (t Tree) Hash() Hash {
	body := t.Bytes()
	h := newHasher()
	h.Write([]byte("tree "))
	h.Write([]byte(strconv.Itoa(len(body))))
	h.Write([]byte{0})
	h.Write(body)
	var out Hash
	copy(out[:], h.Sum(nil))
	return out
}

// mustBeCanonical panics when Tree.Entries violates the sorted-unique
// invariant. Named so a stack trace says which invariant broke.
func mustBeCanonical(t Tree) {
	const invariant = "cas.Tree: Entries must be sorted by SortKey and unique"
	for i := 1; i < len(t.Entries); i++ {
		if t.Entries[i-1].SortKey() >= t.Entries[i].SortKey() {
			panic(invariant + ": " + t.Entries[i-1].SortKey() + " >= " + t.Entries[i].SortKey())
		}
	}
}

// appendMode writes the mode in canonical (unpadded) octal.
func appendMode(buf []byte, mode uint32) []byte {
	var tmp [8]byte
	i := len(tmp)
	for {
		i--
		tmp[i] = byte('0' + mode&7)
		mode >>= 3
		if mode == 0 {
			break
		}
	}
	return append(buf, tmp[i:]...)
}

// modeString renders mode the way appendMode does, for byte comparison when
// parsing.
func modeString(mode uint32) string { return string(appendMode(nil, mode)) }

// isCanonicalMode reports whether mode is one of the three modes a workspace
// tree may use.
func isCanonicalMode(mode uint32) bool {
	return mode == ModeTree || mode == ModeFile || mode == ModeExecFile
}

// modeToEntry maps a canonical mode back to (Kind, Exec).
func modeToEntry(mode uint32) (Kind, bool, error) {
	switch mode {
	case ModeTree:
		return KindDir, false, nil
	case ModeFile:
		return KindFile, false, nil
	case ModeExecFile:
		return KindFile, true, nil
	}
	return 0, false, invalidErr("mode %o is not canonical", mode)
}

// validateName enforces the fsck_tree subset that applies to single-segment
// workspace paths.
func validateName(name string) error {
	if name == "" {
		return invalidErr("empty entry name")
	}
	if name == "." || name == ".." {
		return invalidErr("entry name %q is a directory traversal token", name)
	}
	if strings.ContainsAny(name, "/\x00") {
		return invalidErr("entry name %q contains a path separator or NUL", name)
	}
	if !utf8.ValidString(name) {
		return invalidErr("entry name %q is not valid UTF-8", name)
	}
	return nil
}

// ParseTreeBytes decodes Git tree bytes and REQUIRES them to be the canonical
// encoding of the entries they describe.
//
// Rejecting non-canonical input is a security property, not tidiness: if two
// byte strings parsed to the same Tree, any code path that hashed the input
// bytes instead of the canonical form would admit a hash collision. Exactly one
// encoding is accepted per entry set.
func ParseTreeBytes(b []byte) (Tree, error) {
	var (
		entries []Entry
		off     int
		prevKey string
	)
	for off < len(b) {
		e, next, err := parseTreeEntry(b, off)
		if err != nil {
			return Tree{}, err
		}
		off = next

		key := e.SortKey()
		if key == prevKey {
			return Tree{}, canonicalErr("duplicate entry %q", e.Name)
		}
		if key < prevKey {
			return Tree{}, canonicalErr("entries out of canonical order: %q after %q", key, prevKey)
		}
		prevKey = key
		entries = append(entries, e)
	}
	return Tree{Entries: entries}, nil
}

// parseTreeEntry decodes one "<mode> <name>\x00<digest>" record starting at
// off and returns the entry plus the offset just past it.
func parseTreeEntry(b []byte, off int) (Entry, int, error) {
	start := off

	// mode
	modeStart := off
	var mode uint32
	for off < len(b) && b[off] >= '0' && b[off] <= '7' {
		if off-modeStart >= maxModeDigits {
			return Entry{}, 0, canonicalErr("mode field longer than %d octal digits at offset %d", maxModeDigits, modeStart)
		}
		mode = mode<<3 | uint32(b[off]-'0')
		off++
	}
	if off == modeStart {
		return Entry{}, 0, canonicalErr("missing mode at offset %d", modeStart)
	}
	if off >= len(b) || b[off] != ' ' {
		return Entry{}, 0, canonicalErr("missing space after mode at offset %d", off)
	}
	rawMode := string(b[modeStart:off])
	off++

	// name
	nameStart := off
	for off < len(b) && b[off] != 0 {
		if b[off] == '/' {
			return Entry{}, 0, canonicalErr("entry name at offset %d contains '/'", nameStart)
		}
		off++
	}
	if off >= len(b) {
		return Entry{}, 0, canonicalErr("unterminated entry name at offset %d", nameStart)
	}
	name := string(b[nameStart:off])
	off++ // NUL

	// digest
	if off+digestLen > len(b) {
		return Entry{}, 0, canonicalErr("truncated hash for entry %q at offset %d", name, off)
	}
	var hash Hash
	copy(hash[:], b[off:off+digestLen])
	off += digestLen

	if rawMode != modeString(mode) {
		return Entry{}, 0, canonicalErr("non-canonical mode spelling %q at offset %d", rawMode, start)
	}
	kind, exec, err := modeToEntry(mode)
	if err != nil {
		return Entry{}, 0, err
	}
	if err := validateName(name); err != nil {
		return Entry{}, 0, err
	}
	if hash.IsZero() {
		return Entry{}, 0, invalidErr("entry %q has the null hash", name)
	}
	return Entry{Name: name, Kind: kind, Exec: exec, Hash: hash}, off, nil
}

// canonicalErr builds an ErrNonCanonical-wrapped error.
func canonicalErr(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrNonCanonical}, args...)...)
}

// invalidErr builds an ErrInvalidEntry-wrapped error.
func invalidErr(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalidEntry}, args...)...)
}

// isCanonicalError reports whether err is a canonical-form rejection. Tests
// assert this so a parser cannot "reject" input by panicking or by returning
// an unrelated internal error.
func isCanonicalError(err error) bool {
	return errors.Is(err, ErrNonCanonical) || errors.Is(err, ErrInvalidEntry)
}
