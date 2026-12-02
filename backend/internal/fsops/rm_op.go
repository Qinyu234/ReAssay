package fsops

import (
	"context"
	"os"
)

type RmArgs struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id,omitempty"`

	Recursive bool `json:"recursive,omitempty"`
}

type RmResult struct {
	Path string       `json:"path"`
	Comp Compensation `json:"-"`
}

func (o *Ops) Rm(ctx context.Context, args RmArgs) (RmResult, error) {
	name, err := o.gateWriteTarget(ctx, "rm", args.Path)
	if err != nil {
		return RmResult{}, err
	}
	fi, err := o.root.Lstat(name)
	if err != nil {
		return RmResult{}, classifyRmTarget(name, err)
	}
	if fi.IsDir() {
		return o.rmDirectory(ctx, name, args.Recursive)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return o.rmSymlink(name)
	}
	return o.rmFile(name)
}

func classifyRmTarget(name string, err error) error {
	if isNotExist(err) {
		return wrapErrorf(CodeNotFound, err, "rm %q: no such file", name).
			withDetail("path", name)
	}
	return ioError("lstat", name, err)
}

func (o *Ops) rmDirectory(ctx context.Context, name string, recursive bool) (RmResult, error) {
	if !recursive {
		return RmResult{}, newErrorf(CodeIsDir, "rm %q: is a directory (use recursive)", name).
			withDetail("path", name)
	}
	return o.rmTree(ctx, name)
}

func (o *Ops) rmSymlink(name string) (RmResult, error) {
	target, linkErr := o.root.Readlink(name)
	if linkErr != nil {
		return RmResult{}, ioError("readlink", name, linkErr)
	}
	if err := o.root.Remove(name); err != nil {
		return RmResult{}, ioError("remove", name, err)
	}
	return RmResult{
		Path: name,
		Comp: Compensation{
			Op:    "fs_rm",
			Steps: []Step{{Kind: StepSymlink, Path: name, Target: target}},
		},
	}, nil
}

func (o *Ops) rmFile(name string) (RmResult, error) {
	data, err := o.root.ReadFile(name)
	if err != nil {
		return RmResult{}, ioError("read", name, err)
	}
	digest, err := o.putPreImage(data)
	if err != nil {
		return RmResult{}, err
	}
	if err := o.root.Remove(name); err != nil {
		return RmResult{}, ioError("remove", name, err)
	}
	return RmResult{
		Path: name,
		Comp: Compensation{
			Op:    "fs_rm",
			Steps: []Step{{Kind: StepRebindPath, Path: name, Digest: digest}},
		},
	}, nil
}
