package cas

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	ModeTree uint32 = 0o40000

	ModeFile uint32 = 0o100644

	ModeExecFile uint32 = 0o100755
)

const (
	maxModeDigits = 6

	digestLen = 32

	entryOverheadBytes = 2 + digestLen

	utf8RuneSelf = 0x20
)

type Kind uint8

const (
	KindFile Kind = iota

	KindDir
)

func (k Kind) String() string {
	if k == KindDir {
		return "dir"
	}
	return "file"
}

type Entry struct {
	Name string

	Kind Kind

	Exec bool

	Hash Hash
}

func (e Entry) SortKey() string {
	if e.Kind == KindDir {
		return e.Name + "/"
	}
	return e.Name
}

func (e Entry) Mode() uint32 {
	if e.Kind == KindDir {
		return ModeTree
	}
	if e.Exec {
		return ModeExecFile
	}
	return ModeFile
}

type Tree struct {
	Entries []Entry
}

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

func sortEntries(entries []Entry) {

	sortSlice(entries, func(a, b Entry) bool { return a.SortKey() < b.SortKey() })
}

func (t Tree) OrderedNames() []string {
	out := make([]string, len(t.Entries))
	for i, e := range t.Entries {
		out[i] = e.Name
	}
	return out
}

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

func (t Tree) Lookup(name string) (Entry, bool) {
	for _, e := range t.Entries {
		if e.Name == name {
			return e, true
		}
	}
	return Entry{}, false
}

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

func mustBeCanonical(t Tree) {
	const invariant = "cas.Tree: Entries must be sorted by SortKey and unique"
	for i := 1; i < len(t.Entries); i++ {
		if t.Entries[i-1].SortKey() >= t.Entries[i].SortKey() {
			panic(invariant + ": " + t.Entries[i-1].SortKey() + " >= " + t.Entries[i].SortKey())
		}
	}
}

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

func modeString(mode uint32) string { return string(appendMode(nil, mode)) }

func isCanonicalMode(mode uint32) bool {
	return mode == ModeTree || mode == ModeFile || mode == ModeExecFile
}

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

func parseTreeEntry(b []byte, off int) (Entry, int, error) {
	start := off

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
	off++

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

func canonicalErr(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrNonCanonical}, args...)...)
}

func invalidErr(format string, args ...any) error {
	return fmt.Errorf("%w: "+format, append([]any{ErrInvalidEntry}, args...)...)
}

func isCanonicalError(err error) bool {
	return errors.Is(err, ErrNonCanonical) || errors.Is(err, ErrInvalidEntry)
}
