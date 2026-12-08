package fsops

import (
	"os"
	"sync/atomic"
	"time"
)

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

type Guard interface {
	Clean(rel string) (string, error)
}

type BlobStore interface {
	Put(data []byte) (digest string, err error)
	Get(digest string) ([]byte, error)
}

type Options struct {
	Root Root

	Gate Gate

	Guard Guard

	Blobs BlobStore

	Fold func(string) string

	Clock   Clock
	Entropy Entropy

	testLog *callLog
}

type Ops struct {
	root    Root
	gate    Gate
	guard   Guard
	blobs   BlobStore
	fold    func(string) string
	clock   Clock
	temp    *tempNamer
	tempSeq atomic.Uint64

	log *callLog
}

func New(opts Options, options ...Option) (*Ops, error) {
	for _, apply := range options {
		apply(&opts)
	}
	if opts.Root == nil {
		return nil, newError(CodeInternal, "fsops: nil Root")
	}
	if opts.Gate == nil {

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

func TestCallLog(l *callLog) Option { return func(o *Options) { o.testLog = l } }

type Option func(*Options)

func (o *Ops) nextTempSuffix() string { return o.temp.suffix(o.tempSeq.Add(1)) }
