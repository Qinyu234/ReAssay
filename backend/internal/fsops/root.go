package fsops

import (
	"os"
	"sync/atomic"
	"time"
)

// Root is the narrow, local view of internal/securepath's mount handle. It is
// declared here rather than imported so this package compiles whether or not the
// securepath sibling is ready; at integration the parent wires an *os.Root
// (Go >= 1.25) straight in, because this method set is a strict subset of it.
//
// invariant: the only strings that reach these methods are the canonical
// forward-slash names returned by Guard.Clean. There is no method here that takes
// a path and returns another path, so no operator can re-open by string a
// component the securepath walk already resolved (research item 16: "handles out,
// never path strings"). The fake Root in tests asserts this by refusing any name
// it would not confine.
type Root interface {
	Open(name string) (*os.File, error)
	OpenFile(name string, flag int, perm os.FileMode) (*os.File, error)
	Create(name string) (*os.File, error)
	Mkdir(name string, perm os.FileMode) error
	MkdirAll(name string, perm os.FileMode) error
	Remove(name string) error
	RemoveAll(name string) error
	Rename(oldname, newname string) error
	Stat(name string) (os.FileInfo, error)
	Lstat(name string) (os.FileInfo, error)
	ReadDir(name string) ([]os.DirEntry, error)
	ReadFile(name string) ([]byte, error)
	WriteFile(name string, data []byte, perm os.FileMode) error
	Chmod(name string, mode os.FileMode) error
	Chtimes(name string, atime, mtime time.Time) error
	Link(oldname, newname string) error
	Symlink(oldname, newname string) error
	Readlink(name string) (string, error)
	Name() string
}

// Guard is the lexical half of the safe-path resolver (internal/securepath,
// research item 16). Clean pins this contract:
//
//   - reject any component that is `..`, `.`, empty or absolute, and any path
//     with a drive letter, UNC prefix or separator-only form;
//   - reject NTFS ADS (`:` anywhere), 8.3 aliases, reserved device names,
//     trailing dots/spaces, and (workspace.md §1) `.git`/`.env`/`.reassay`;
//   - return the canonical forward-slash form, which is also the form used for
//     snapshot keys and ignore matching (the single-folded-form invariant);
//   - never touch the filesystem: it is a pure function of the string.
//
// invariant: a Guard that returns ("", nil) is treated by this package as a
// refusal, so an operator can never open the mount root by accident.
type Guard interface {
	Clean(rel string) (string, error)
}

// BlobStore is the CAS half of the compensation contract (internal/cas). Put must
// be durable before it returns; the digest it returns is the opaque handle a
// Compensation carries. Operators that never mutate may be constructed with a nil
// BlobStore, and a mutating operator fails closed when it is nil.
type BlobStore interface {
	Put(data []byte) (digest string, err error)
	Get(digest string) ([]byte, error)
}

// Options is the explicit construction config (style.md §5.10: no ambient
// config, parsed once and passed as values).
type Options struct {
	// Root is the mount handle. Mandatory.
	Root Root
	// Gate is the authority boundary. Mandatory: there is no unrestricted mode.
	Gate Gate
	// Guard is the lexical validator. Mandatory.
	Guard Guard
	// Blobs is the CAS. Required only by mutating operators.
	Blobs BlobStore
	// Fold canonicalises a path component on case-insensitive hosts. nil means
	// case-sensitive (Linux). It must be the same fold securepath and the
	// snapshot keys use, or ignore-matching and identity diverge.
	Fold func(string) string
	// Clock and Entropy are injected so tests and replays are deterministic.
	// nil selects the system source.
	Clock   Clock
	Entropy Entropy
	// testLog is the shared ordering ledger, set only by TestCallLog.
	testLog *callLog
}

// Ops is the operator set bound to one mount. A mount gets exactly one Ops value,
// mirroring "one *os.Root per mount opened at registration".
type Ops struct {
	root    Root
	gate    Gate
	guard   Guard
	blobs   BlobStore
	fold    func(string) string
	clock   Clock
	temp    *tempNamer
	tempSeq atomic.Uint64
	// log is nil in production and non-nil in tests, where it is the shared ordering
	// ledger the fake boundary implementations append to.
	log *callLog
}

// New binds the boundaries. It validates and freezes its inputs (style.md §5.3):
// every later call reads only these fields.
func New(opts Options, options ...Option) (*Ops, error) {
	for _, apply := range options {
		apply(&opts)
	}
	if opts.Root == nil {
		return nil, newError(CodeInternal, "fsops: nil Root")
	}
	if opts.Gate == nil {
		// invariant: there is no nil-authority default; an unrestricted mode is
		// exactly the failure the Gate exists to prevent.
		return nil, newError(CodeInternal, "fsops: nil Gate")
	}
	if opts.Guard == nil {
		return nil, newError(CodeInternal, "fsops: nil Guard")
	}
	clock := opts.Clock
	if clock == nil {
		clock = systemClock{}
	}
	entropy := opts.Entropy
	if entropy == nil {
		entropy = cryptoEntropy{}
	}
	return &Ops{
		root:  opts.Root,
		gate:  opts.Gate,
		guard: opts.Guard,
		blobs: opts.Blobs,
		fold:  opts.Fold,
		clock: clock,
		temp:  &tempNamer{entropy: entropy},
		log:   opts.testLog,
	}, nil
}

// TestCallLog is the test-only hook that installs the shared ordering ledger. Keeping
// it on Options rather than on Ops means production construction cannot set it.
func TestCallLog(l *callLog) Option { return func(o *Options) { o.testLog = l } }

// Option customises construction. It exists only for the test log hook today; naming
// it keeps the production signature stable if another seam is added.
type Option func(*Options)

// nextTempSuffix allocates a suffix for this Ops.
func (o *Ops) nextTempSuffix() string { return o.temp.suffix(o.tempSeq.Add(1)) }
