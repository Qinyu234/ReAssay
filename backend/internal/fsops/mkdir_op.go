package fsops

import (
	"context"
	"errors"
	"io/fs"
	"os"
)

// MkdirArgs is fs_mkdir.
type MkdirArgs struct {
	Path string      `json:"path"`
	Mode os.FileMode `json:"-"`
	// All creates missing parents, mapping to Root.MkdirAll.
	All bool `json:"all,omitempty"`
}

// MkdirResult reports creation and compensation.
type MkdirResult struct {
	Path string       `json:"path"`
	Comp Compensation `json:"-"`
}

// Mkdir creates one directory, or a chain when All.
//
// Compensation is StepRemoveTree when the directory did not exist. When All created
// several levels, that single step still suffices: the deepest created directory
// takes its children with it and no pre-existing parent is touched.
func (o *Ops) Mkdir(ctx context.Context, args MkdirArgs) (MkdirResult, error) {
	name, err := o.gateWriteTarget(ctx, "mkdir", args.Path)
	if err != nil {
		return MkdirResult{}, err
	}
	if done, err := o.mkdirPreState(name); err != nil || done {
		return MkdirResult{Path: name, Comp: Compensation{Op: "fs_mkdir"}}, err
	}
	mode := args.Mode
	if mode == 0 {
		mode = DefaultDirMode
	}
	var mkErr error
	if args.All {
		mkErr = o.root.MkdirAll(name, mode)
	} else {
		mkErr = o.root.Mkdir(name, mode)
	}
	if mkErr != nil {
		return MkdirResult{}, classifyMkdir(name, mkErr)
	}
	return MkdirResult{
		Path: name,
		Comp: Compensation{
			Op:    "fs_mkdir",
			Steps: []Step{{Kind: StepRemoveTree, Path: name}},
		},
	}, nil
}

// mkdirPreState reports whether the target already exists as a directory (in which
// case Mkdir is an idempotent success with nothing to compensate) and refuses when a
// file is in the way.
func (o *Ops) mkdirPreState(name string) (bool, error) {
	fi, err := o.root.Stat(name)
	if err != nil {
		if isNotExist(err) {
			return false, nil
		}
		return false, ioError("stat", name, err)
	}
	if fi.IsDir() {
		return true, nil
	}
	return false, newErrorf(CodeExists, "mkdir %q: a file is in the way", name).
		withDetail("path", name)
}

// classifyMkdir maps a Mkdir/MkdirAll failure.
func classifyMkdir(name string, err error) error {
	switch {
	case isExist(err):
		return wrapErrorf(CodeExists, err, "mkdir %q: already exists", name).
			withDetail("path", name)
	case isNotExist(err):
		return wrapErrorf(CodeNotFound, err, "mkdir %q: parent is missing", name).
			withDetail("path", name)
	default:
		return ioError("mkdir", name, err)
	}
}

// RmdirArgs is fs_rmdir (empty-directory lifecycle only).
type RmdirArgs struct {
	Path string `json:"path"`
}

// RmdirResult reports removal and compensation.
type RmdirResult struct {
	Path string       `json:"path"`
	Comp Compensation `json:"-"`
}

// Rmdir removes an empty directory.
//
// # Compensation honesty
//
// The primitive set has no "restore mode and ACLs" step, and claiming one would be
// a fabricated undo. StepMakeDir restores existence, name and mode -- the properties
// this system models -- and the record says exactly that by carrying Mode rather
// than pretending to be a full restore. Ownership is out of scope and is not claimed.
func (o *Ops) Rmdir(ctx context.Context, args RmdirArgs) (RmdirResult, error) {
	name, err := o.gateWriteTarget(ctx, "rmdir", args.Path)
	if err != nil {
		return RmdirResult{}, err
	}
	fi, err := o.rmdirPreState(name)
	if err != nil {
		return RmdirResult{}, err
	}
	// Root.Remove on a directory is the rmdir syscall; RemoveAll would delete
	// content, which fs_rmdir must never do.
	if err := o.root.Remove(name); err != nil {
		return RmdirResult{}, classifyRmdir(name, err)
	}
	return RmdirResult{
		Path: name,
		Comp: Compensation{
			Op: "fs_rmdir",
			Steps: []Step{{
				Kind: StepMakeDir,
				Path: name,
				Mode: uint32(fi.Mode().Perm()),
			}},
		},
	}, nil
}

// rmdirPreState requires an existing directory.
func (o *Ops) rmdirPreState(name string) (os.FileInfo, error) {
	fi, err := o.root.Stat(name)
	if err != nil {
		if isNotExist(err) {
			return nil, wrapErrorf(CodeNotFound, err, "rmdir %q: no such directory", name).
				withDetail("path", name)
		}
		return nil, ioError("stat", name, err)
	}
	if !fi.IsDir() {
		return nil, newErrorf(CodeNotDir, "rmdir %q: not a directory", name).
			withDetail("path", name)
	}
	return fi, nil
}

// classifyRmdir maps a Remove failure.
func classifyRmdir(name string, err error) error {
	if isNotEmpty(err) {
		return wrapErrorf(CodeNotEmpty, err, "rmdir %q: directory is not empty", name).
			withDetail("path", name)
	}
	return ioError("rmdir", name, err)
}

// isNotEmpty reports a non-empty-directory failure. Windows returns
// ERROR_DIR_NOT_EMPTY; Unix returns ENOTEMPTY or EEXIST. Portable Go exposes neither
// errno here (io/fs maps only the generic sentinels), so the syscall text is the
// only available signal, and it is checked narrowly: a false negative degrades to
// ErrIO, which is still a refusal.
func isNotEmpty(err error) bool {
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return false
	}
	s := err.Error()
	return containsFold(s, "not empty") || containsFold(s, "directory is not empty")
}
