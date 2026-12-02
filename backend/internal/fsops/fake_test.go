package fsops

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

type fakeGate struct {
	log *callLog

	denyRead  map[string]bool
	denyWrite map[string]bool

	errRead error

	commits int
	mu      sync.Mutex
}

func newFakeGate(log *callLog) *fakeGate {
	return &fakeGate{log: log, denyRead: map[string]bool{}, denyWrite: map[string]bool{}}
}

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

func (g *fakeGate) taintCommits() int {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.commits
}

type hazardKind string

const (
	hazardNone hazardKind = ""

	hazardParent hazardKind = "parent traversal"

	hazardAbsolute hazardKind = "absolute"

	hazardADS hazardKind = "ads"

	hazardShortName hazardKind = "8.3 alias"

	hazardReserved hazardKind = "reserved name"

	hazardTrailingDot hazardKind = "trailing dot/space"

	hazardBackslash hazardKind = "backslash"

	hazardEmpty hazardKind = "empty component"
)

type fakeRoot struct {
	base string
	log  *callLog

	refusals map[hazardKind]int
	mu       sync.Mutex
}

func newFakeRoot(base string, log *callLog) *fakeRoot {
	return &fakeRoot{base: base, log: log, refusals: map[hazardKind]int{}}
}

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

type hazardError struct {
	kind hazardKind
	name string
}

func (e *hazardError) Error() string { return "fakeRoot refused " + string(e.kind) + ": " + e.name }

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

var reservedNames = map[string]bool{
	"con": true, "prn": true, "aux": true, "nul": true,
	"com1": true, "com2": true, "com3": true, "com4": true, "com5": true,
	"com6": true, "com7": true, "com8": true, "com9": true,
	"lpt1": true, "lpt2": true, "lpt3": true, "lpt4": true, "lpt5": true,
	"lpt6": true, "lpt7": true, "lpt8": true, "lpt9": true,
}

func isReservedName(comp string) bool {
	stem := comp
	if i := strings.IndexByte(stem, '.'); i >= 0 {
		stem = stem[:i]
	}
	return reservedNames[strings.ToLower(strings.TrimRight(stem, " "))]
}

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

func (r *fakeRoot) resolve(kind callKind, name string) (string, error) {
	if err := r.check(name); err != nil {
		return "", err
	}
	r.log.add(kind, name)
	return r.hostPath(name), nil
}

func (r *fakeRoot) hostPath(name string) string {
	if name == "" || name == "." {
		return r.base
	}

	return path.Join(r.base, name)
}

func (r *fakeRoot) resolveRoot(kind callKind) (string, error) {
	r.log.add(kind, mountRoot)
	return r.base, nil
}

func (r *fakeRoot) Open(name string) (*os.File, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.Open(p)
}

func (r *fakeRoot) OpenFile(name string, flag int, perm os.FileMode) (*os.File, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.OpenFile(p, flag, perm)
}

func (r *fakeRoot) Create(name string) (*os.File, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.Create(p)
}

func (r *fakeRoot) Mkdir(name string, perm os.FileMode) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.Mkdir(p, perm)
}

func (r *fakeRoot) MkdirAll(name string, perm os.FileMode) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.MkdirAll(p, perm)
}

func (r *fakeRoot) Remove(name string) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.Remove(p)
}

func (r *fakeRoot) RemoveAll(name string) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.RemoveAll(p)
}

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

func (r *fakeRoot) Stat(name string) (os.FileInfo, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.Stat(p)
}

func (r *fakeRoot) Lstat(name string) (os.FileInfo, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.Lstat(p)
}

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

func (r *fakeRoot) ReadFile(name string) ([]byte, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return nil, err
	}
	return os.ReadFile(p)
}

func (r *fakeRoot) WriteFile(name string, data []byte, perm os.FileMode) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, perm)
}

func (r *fakeRoot) Chmod(name string, mode os.FileMode) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.Chmod(p, mode)
}

func (r *fakeRoot) Chtimes(name string, atime, mtime time.Time) error {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return err
	}
	return os.Chtimes(p, atime, mtime)
}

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

func (r *fakeRoot) Symlink(oldname, newname string) error {
	to, err := r.resolve(callRootOpen, newname)
	if err != nil {
		return err
	}

	return os.Symlink(oldname, to)
}

func (r *fakeRoot) Readlink(name string) (string, error) {
	p, err := r.resolve(callRootOpen, name)
	if err != nil {
		return "", err
	}
	return os.Readlink(p)
}

func (r *fakeRoot) Name() string { return r.base }

func (r *fakeRoot) refusalCount(kind hazardKind) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.refusals[kind]
}

type fakeGuard struct{}

func (fakeGuard) Clean(rel string) (string, error) {

	if rel == "." {
		return "", &hazardError{kind: hazardParent, name: rel}
	}
	if kind := classifyHazard(rel); kind != hazardNone {
		return "", &hazardError{kind: kind, name: rel}
	}
	return strings.TrimSuffix(rel, "/"), nil
}

type fakeBlobs struct {
	mu    sync.Mutex
	data  map[string][]byte
	order []string
}

func newFakeBlobs() *fakeBlobs {
	return &fakeBlobs{data: map[string][]byte{}}
}

func (b *fakeBlobs) Put(data []byte) (string, error) {
	digest := contentDigest(data)
	b.mu.Lock()
	defer b.mu.Unlock()
	b.data[digest] = append([]byte(nil), data...)
	b.order = append(b.order, digest)
	return digest, nil
}

func (b *fakeBlobs) Get(digest string) ([]byte, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	data, ok := b.data[digest]
	if !ok {
		return nil, errors.New("fakeBlobs: unknown digest " + digest)
	}
	return append([]byte(nil), data...), nil
}

func (b *fakeBlobs) puts() []string {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]string(nil), b.order...)
}

func contentDigest(data []byte) string {
	var sb strings.Builder
	for _, c := range data {
		sb.WriteByte('a' + c%26)
	}

	return itoa(len(data)) + ":" + sb.String()
}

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

var _ = io.Discard
