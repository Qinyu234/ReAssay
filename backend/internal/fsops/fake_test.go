package fsops

// This file holds the test doubles that make the authority and path invariants
// assertable rather than aspirational.
//
// # Why they share one log
//
// The property "gate before bytes" is a statement about the *relative order* of two
// calls made through two different interfaces. Two independent recorders cannot
// express it, so the gate and the root append to one shared log and the assertions
// read it. That is the whole reason these are hand-written rather than mocks of a
// mocking library.

import (
	"context"
	"errors"
	"io"
	"os"
	"path"
	"strings"
	"sync"
	"time"
)

// callKind labels one entry in the shared log.
type callKind string

const (
	// callGateRead is Gate.CheckRead.
	callGateRead callKind = "gate.read"
	// callGateWrite is Gate.CheckWrite.
	callGateWrite callKind = "gate.write"
	// callRootOpen is any Root method that hands out content or metadata.
	callRootOpen callKind = "root.open"
)

// call is one logged event.
type call struct {
	kind callKind
	path string
}

// callLog is the shared, ordered event log.
type callLog struct {
	mu      sync.Mutex
	entries []call
}

// add appends one event.
func (l *callLog) add(kind callKind, p string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = append(l.entries, call{kind: kind, path: p})
}

// snapshot copies the log.
func (l *callLog) snapshot() []call {
	l.mu.Lock()
	defer l.mu.Unlock()
	out := make([]call, len(l.entries))
	copy(out, l.entries)
	return out
}

// reset clears the log.
func (l *callLog) reset() {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.entries = nil
}

// indexOf returns the index of the first matching entry, or -1.
func (l *callLog) indexOf(kind callKind, p string) int {
	l.mu.Lock()
	defer l.mu.Unlock()
	for i, e := range l.entries {
		if e.kind == kind && (p == "" || e.path == p) {
			return i
		}
	}
	return -1
}

// fakeGate is a Gate that records and can refuse. A refusal is configured per path so
// a test can prove that the bytes never appeared, not merely that an error was
// returned.
type fakeGate struct {
	log *callLog
	// denyRead and denyWrite are exact path matches, so a test states precisely what
	// is refused instead of pattern-matching.
	denyRead  map[string]bool
	denyWrite map[string]bool
	// errRead overrides the refusal error, for the "gate returns a typed error"
	// branch.
	errRead error
	// commits counts successful read authorisations, standing in for the taint
	// commit that the real Gate performs synchronously.
	commits int
	mu      sync.Mutex
}

// newFakeGate builds a permissive gate bound to log.
func newFakeGate(log *callLog) *fakeGate {
	return &fakeGate{log: log, denyRead: map[string]bool{}, denyWrite: map[string]bool{}}
}

// CheckRead records the authorisation before deciding, so the log shows the attempt
// even when it is refused.
func (g *fakeGate) CheckRead(ctx context.Context, p string) error {
	g.log.add(callGateRead, p)
	if err := ctx.Err(); err != nil {
		return err
	}
	if g.denyRead[p] {
		if g.errRead != nil {
			return g.errRead
		}
		return errors.New("gate: read denied")
	}
	g.mu.Lock()
	g.commits++
	g.mu.Unlock()
	return nil
}

// CheckWrite records the authorisation.
func (g *fakeGate) CheckWrite(ctx context.Context, p string) error {
	g.log.add(callGateWrite, p)
	if err := ctx.Err(); err != nil {
		return err
	}
	if g.denyWrite[p] {
		return errors.New("gate: write denied")
	}
	return nil
}

// taintCommits reports how many read authorisations succeeded.
func (g *fakeGate) taintCommits() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.commits
}

// hazardKind classifies why fakeRoot refused a name. The set mirrors the NTFS hazard
// table in research item 16, so a test can assert *which* rule fired rather than only
// that something did.
type hazardKind string

const (
	// hazardNone means the name was accepted.
	hazardNone hazardKind = ""
	// hazardParent means a ".." component.
	hazardParent hazardKind = "parent traversal"
	// hazardAbsolute means a rooted or drive-qualified name.
	hazardAbsolute hazardKind = "absolute"
	// hazardADS means a ':' anywhere, which is an NTFS alternate data stream.
	hazardADS hazardKind = "ads"
	// hazardShortName means an 8.3 alias shape.
	hazardShortName hazardKind = "8.3 alias"
	// hazardReserved means a reserved device name.
	hazardReserved hazardKind = "reserved name"
	// hazardTrailingDot means a trailing dot or space.
	hazardTrailingDot hazardKind = "trailing dot/space"
	// hazardBackslash means a Windows separator leaked into the canonical form.
	hazardBackslash hazardKind = "backslash"
	// hazardEmpty means an empty component (doubled separator).
	hazardEmpty hazardKind = "empty component"
)

// fakeRoot wraps a real temporary directory but refuses exactly the names a hardened
// securepath.Root would refuse, and records every accepted call. It is deliberately a
// *real* filesystem underneath: the operators' correctness depends on real rename and
// directory semantics, and a fully in-memory fake would test the fake.
type fakeRoot struct {
	// base is the host directory that stands in for the mount.
	base string
	log  *callLog
	// refusals counts rejected names by rule, so a fuzz corpus can assert that the
	// attack strings were rejected *and* for the right reason.
	refusals map[hazardKind]int
	mu       sync.Mutex
}

// newFakeRoot binds a fake root to an existing temp directory.
func newFakeRoot(base string, log *callLog) *fakeRoot {
	return &fakeRoot{base: base, log: log, refusals: map[hazardKind]int{}}
}

// check implements the hazard table and records the refusal.
func (r *fakeRoot) check(name string) error {
	kind := classifyHazard(name)
	if kind == hazardNone {
		return nil
	}
	r.mu.Lock()
	r.refusals[kind]++
	r.mu.Unlock()
	return &hazardError{kind: kind, name: name}
}

// hazardError is the error fakeRoot returns for a refused name.
type hazardError struct {
	kind hazardKind
	name string
}

// Error implements error.
func (e *hazardError) Error() string { return "fakeRoot refused " + string(e.kind) + ": " + e.name }

// classifyHazard applies the lexical rules of research item 16 to one name.
func classifyHazard(name string) hazardKind {
	if name == "" {
		return hazardEmpty
	}
	if strings.Contains(name, "\\") {
		return hazardBackslash
	}
	if strings.HasPrefix(name, "/") {
		return hazardAbsolute
	}
	if len(name) >= 2 && name[1] == ':' {
		return hazardAbsolute
	}
	if strings.Contains(name, ":") {
		return hazardADS
	}
	// A NUL byte cannot be expressed to any OS call; treat it as a malformed component
	// rather than letting it reach the syscall layer.
	if strings.ContainsRune(name, 0) {
		return hazardEmpty
	}
	for _, comp := range strings.Split(name, "/") {
		if comp == "" {
			return hazardEmpty
		}
		if comp == ".." {
			return hazardParent
		}
		if strings.HasSuffix(comp, ".") || strings.HasSuffix(comp, " ") {
			return hazardTrailingDot
		}
		if isReservedName(comp) {
			return hazardReserved
		}
		if isShortNameShape(comp) {
			return hazardShortName
		}
	}
	return hazardNone
}

// reservedNames is the DOS device set, matched case-insensitively up to the first dot.
var reservedNames = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true,
	"com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true,
	"lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

// isReservedName reports a DOS device name, checking the stem before the first dot.
func isReservedName(comp string) bool {
	stem := comp
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		stem = stem[:i]
	}
	return reservedNames[strings.ToLower(strings.TrimRight(stem, " "))]
}

// isShortNameShape reports the 8.3 alias shape: up to six non-dot characters, a tilde,
// digits, and an optional short extension.
func isShortNameShape(comp string) bool {
	i := strings.IndexByte(comp, '~')
	if i <= 0 || i > 6 {
		return false
	}
	rest := comp[i+1:]
	digits := 0
	for digits < len(rest) && rest[digits] >= '0' && rest[digits] <= '9' {
		digits++
	}
	if digits == 0 {
		return false
	}
	rest = rest[digits:]
	if rest == "" {
		return true
	}
	if rest[0] != '.' {
		return false
	}
	ext := rest[1:]
	return len(ext) <= 3 && !strings.Contains(ext, ".")
}

// resolve maps a validated name to its host path and records the call.
func (r *fakeRoot) resolve(kind callKind, name string) (string, error) {
	if err := r.check(name); err != nil {
		return "", err
	}
	r.log.add(kind, name)
	return r.hostPath(name), nil
}

// hostPath joins the mount base and a validated name. This is the only place the fake
// touches the host, and it is safe precisely because check ran first.
func (r *fakeRoot) hostPath(name string) string {
	if name == "" || name == "." {
		return r.base
	}
	// A temp name is derived from an authorised target: the target's own directory plus
	// a dot-prefixed base. It is checked like any other name so a bug in that derivation
	// cannot reach the host unrecorded.
	return path.Join(r.base, name)
}

// resolveRoot is resolve for the mount root, which the walker names "." and which is a
// constant rather than caller input.
func (r *fakeRoot) resolveRoot(kind callKind) (string, error) {
	r.log.add(kind, mountRoot)
	return r.base, nil
}

// Open implements Root.
func (r *fakeRoot) Open(name string) (*os.File, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

// OpenFile implements Root.
func (r *fakeRoot) OpenFile(name string, flag int, perm os.FileMode) (*os.File, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.OpenFile(p, flag, perm)
}

// Create implements Root.
func (r *fakeRoot) Create(name string) (*os.File, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.Create(p)
}

// Mkdir implements Root.
func (r *fakeRoot) Mkdir(name string, perm os.FileMode) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.Mkdir(p, perm)
}

// MkdirAll implements Root.
func (r *fakeRoot) MkdirAll(name string, perm os.FileMode) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.MkdirAll(p, perm)
}

// Remove implements Root.
func (r *fakeRoot) Remove(name string) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.Remove(p)
}

// RemoveAll implements Root.
func (r *fakeRoot) RemoveAll(name string) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.RemoveAll(p)
}

// Rename implements Root.
func (r *fakeRoot) Rename(oldname, newname string) error {
	from, err := r.resolve(callRootOpen, oldname)
	if err != nil {
		return err
	}
	to, err := r.resolve(callRootOpen, newname)
	if err != nil {
		return err
	}
	return os.Rename(from, to)
}

// Stat implements Root.
func (r *fakeRoot) Stat(name string) (os.FileInfo, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.Stat(p)
}

// Lstat implements Root.
func (r *fakeRoot) Lstat(name string) (os.FileInfo, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.Lstat(p)
}

// ReadDir implements Root.
func (r *fakeRoot) ReadDir(name string) ([]os.DirEntry, error) {
	if name == mountRoot {
		p, err := r.resolveRoot(callRootOpen)
		if err != nil {
			return nil, err
		}
		return os.ReadDir(p)
	}
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.ReadDir(p)
}

// ReadFile implements Root.
func (r *fakeRoot) ReadFile(name string) ([]byte, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

// WriteFile implements Root.
func (r *fakeRoot) WriteFile(name string, data []byte, perm os.FileMode) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, perm)
}

// Chmod implements Root.
func (r *fakeRoot) Chmod(name string, mode os.FileMode) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.Chmod(p, mode)
}

// Chtimes implements Root.
func (r *fakeRoot) Chtimes(name string, atime, mtime time.Time) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.Chtimes(p, atime, mtime)
}

// Link implements Root.
func (r *fakeRoot) Link(oldname, newname string) error {
	from, err := r.resolve(callRootOpen, oldname)
	if err != nil {
		return err
	}
	to, err := r.resolve(callRootOpen, newname)
	if err != nil {
		return err
	}
	return os.Link(from, to)
}

// Symlink implements Root.
func (r *fakeRoot) Symlink(oldname, newname string) error {
	to, err := r.resolve(callRootOpen, newname)
	if err != nil {
		return err
	}
	// The link target is written verbatim: it is data, not a path this root resolves.
	return os.Symlink(oldname, to)
}

// Readlink implements Root.
func (r *fakeRoot) Readlink(name string) (string, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return "", err
	}
	return os.Readlink(p)
}

// Name implements Root.
func (r *fakeRoot) Name() string { return r.base }

// refusalCount reports how many names a given rule refused.
func (r *fakeRoot) refusalCount(kind hazardKind) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.refusals[kind]
}

// fakeGuard is the lexical validator. It is intentionally *not* a reimplementation of
// securepath: it calls the same classifyHazard table the fake root uses, so the tests
// prove that the operator refuses hazard paths at the first opportunity rather than
// relying on the root to catch them. The real securepath is strictly stronger.
type fakeGuard struct{}

// Clean implements Guard.
func (fakeGuard) Clean(rel string) (string, error) {
	// The mount root is spelled "." and is not a caller-addressable path for any
	// operator; only the walker uses it, and it never goes through Clean.
	if rel == "." {
		return "", &hazardError{kind: hazardParent, name: rel}
	}
	if kind := classifyHazard(rel); kind != hazardNone {
		return "", &hazardError{kind: kind, name: rel}
	}
	return strings.TrimSuffix(rel, "/"), nil
}

// fakeBlobs is an in-memory CAS that records the order of Put relative to host writes.
//
// It also records every digest it handed out, so the inverse-equality tests can assert
// that a Compensation names blobs that actually exist rather than guessed ones.
type fakeBlobs struct {
	mu    sync.Mutex
	data  map[string][]byte
	order []string
}

// newFakeBlobs builds an empty store.
func newFakeBlobs() *fakeBlobs {
	return &fakeBlobs{data: map[string][]byte{}}
}

// Put implements BlobStore with a content-addressed key.
func (b *fakeBlobs) Put(data []byte) (string, error) {
	digest := contentDigest(data)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data[digest] = append([]byte(nil), data...)
	b.order = append(b.order, digest)
	return digest, nil
}

// Get implements BlobStore.
func (b *fakeBlobs) Get(digest string) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	data, ok := b.data[digest]
	if !ok {
		return nil, errors.New("fakeBlobs: unknown digest " + digest)
	}
	return append([]byte(nil), data...), nil
}

// puts reports the digests in Put order.
func (b *fakeBlobs) puts() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.order...)
}

// contentDigest is a stable, order-sensitive key for a byte slice. It need not be
// cryptographic: these tests never depend on collision resistance, only on
// distinctness.
func contentDigest(data []byte) string {
	var sb strings.Builder
	for _, c := range data {
		sb.WriteByte('a' + c%26)
	}
	// The length prefix keeps "" distinct from a string of 'a's of the same length.
	return itoa(len(data)) + ":" + sb.String()
}

// itoa renders a small non-negative int without importing strconv at the top of this
// file, which is already large.
func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	return string(b[i:])
}

// ensure io is referenced: the file's helpers are used by tests in this package only.
var _ = io.Discard
