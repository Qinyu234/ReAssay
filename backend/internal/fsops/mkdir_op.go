package fsops

import (
	"context"
	"errors"
	"io/fs"
	"os"
)

type MkdirArgs struct {
	Path string      `json:"path"`
	Mode os.FileMode `json:"-"`

	All bool `json:"all,omitempty"`
}

type MkdirResult struct {
	Path string       `json:"path"`
	Comp Compensation `json:"-"`
}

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

type RmdirArgs struct {
	Path string `json:"path"`
}

type RmdirResult struct {
	Path string       `json:"path"`
	Comp Compensation `json:"-"`
}

func (o *Ops) Rmdir(ctx context.Context, args RmdirArgs) (RmdirResult, error) {
	name, err := o.gateWriteTarget(ctx, "rmdir", args.Path)
	if err != nil {
		return RmdirResult{}, err
	}
	fi, err := o.rmdirPreState(name)
	if err != nil {
		return RmdirResult{}, err
	}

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

func classifyRmdir(name string, err error) error {
	if isNotEmpty(err) {
		return wrapErrorf(CodeNotEmpty, err, "rmdir %q: directory is not empty", name).
			withDetail("path", name)
	}
	return ioError("rmdir", name, err)
}

func isNotEmpty(err error) bool {
	if err == nil || errors.Is(err, fs.ErrNotExist) {
		return false
	}
	s := err.Error()
	return containsFold(s, "not empty") || containsFold(s, "directory is not empty")
}
