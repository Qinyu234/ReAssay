package fsops

import (
	"context"
	"os"
)

// RmArgs is fs_rm.
type RmArgs struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id,omitempty"`
	// Recursive maps to fs_rm_r (Tier 2). fs_rm itself refuses directories.
	Recursive bool `json:"recursive,omitempty"`
}

// RmResult reports removal and the compensation that restores the pre-state.
type RmResult struct {
	Path string       `json:"path"`
	Comp Compensation `json:"-"`
}

// Rm removes a file, preserving its bytes in the CAS first.
//
// # Why the CAS write precedes the unlink
//
// The inverse of "this name no longer exists" is "this name names blob B again"
// (StepRebindPath). B must be durable before the unlink, or a crash between the two
// leaves a name no record can restore. That is the CAS-first, host-materialize-second
// ordering of filesystem.md §1 applied to a deletion.
//
// For Recursive the compensation is a flat list -- one StepMakeDir per directory,
// shallowest first, then one StepRebindPath per file -- which makes restoration a
// single forward pass with no recursion.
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

// classifyRmTarget maps an Lstat failure on the removal target.
func classifyRmTarget(name string, err error) error {
	if isNotExist(err) {
		return wrapErrorf(CodeNotFound, err, "rm %q: no such file", name).
			withDetail("path", name)
	}
	return ioError("lstat", name, err)
}

// rmDirectory handles the directory case: refused unless Recursive.
func (o *Ops) rmDirectory(ctx context.Context, name string, recursive bool) (RmResult, error) {
	if !recursive {
		return RmResult{}, newErrorf(CodeIsDir, "rm %q: is a directory (use recursive)", name).
			withDetail("path", name)
	}
	return o.rmTree(ctx, name)
}

// rmSymlink removes a link without reading through it. Reading through the link
// would archive the target's bytes under a name whose inverse (recreate the link)
// differs, which is the one shape the primitive set must not produce.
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

// rmFile removes a regular file after archiving it.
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
