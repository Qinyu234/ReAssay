package fsops

import (
	"context"
	"os"
)

// CpArgs is fs_cp.
type CpArgs struct {
	Src        string `json:"src"`
	Dst        string `json:"dst"`
	BaseSnapID string `json:"base_snap_id,omitempty"`
	// Recursive maps to fs_cp -r (Tier 2).
	Recursive bool `json:"recursive,omitempty"`
	// Overwrite permits replacing an existing dst file.
	Overwrite bool `json:"overwrite,omitempty"`
}

// CpResult reports the resolved destination and the compensation.
type CpResult struct {
	Src   string       `json:"src"`
	Dst   string       `json:"dst"`
	Bytes int64        `json:"bytes"`
	Comp  Compensation `json:"-"`
}

// Cp copies a file or tree, cycle-checked top-down.
//
// # Exact inverse, by construction
//
// A copy is a creation, so its inverse is "this name stops existing": one
// StepRemoveTree of the created name, preceded by a rebind when an existing file was
// clobbered. Because the operator never merges (the target must be absent or a file
// it is permitted to replace), that single removal is exact. It is also the reason no
// library could be adopted: every candidate merges into directories or truncates in
// place, destroying the "was it there before?" bit the record needs (item 20).
//
// # Cycles
//
// A symlink inside the source tree is recreated as a link, never followed, so links
// cannot form a cycle. CpMaxDepth is the belt to Root's own component-walk braces.
func (o *Ops) Cp(ctx context.Context, args CpArgs) (CpResult, error) {
	req := pairRequest{
		ctx:          ctx,
		op:           opNameCopy,
		srcArg:       args.Src,
		dstArg:       args.Dst,
		overwrite:    args.Overwrite,
		srcMustBeDir: hasTrailingSlash(args.Src),
		dstMustBeDir: hasTrailingSlash(args.Dst),
	}
	pair, err := o.resolvePair(req)
	if err != nil {
		return CpResult{}, err
	}
	if pair.srcIsDir && !args.Recursive {
		return CpResult{}, newErrorf(CodeIsDir, "cp %q: is a directory (use recursive)", pair.src).
			withDetail("path", pair.src)
	}
	// Both names were authorised inside resolvePair, before any pre-state read.
	// The clobbered target's bytes are captured before the copy overwrites them, but the
	// step is placed after the removal in the compensation list so that applying it in
	// order restores the file rather than deleting it.
	var clobberStep Step
	hasClobber := false
	if pair.clobber {
		step, err := o.clobberStep(pair.target)
		if err != nil {
			return CpResult{}, err
		}
		clobberStep, hasClobber = step, true
	}
	copied, err := o.copyAny(ctx, pair)
	if err != nil {
		return CpResult{}, err
	}
	steps := []Step{{Kind: StepRemoveTree, Path: pair.target}}
	if hasClobber {
		steps = append(steps, clobberStep)
	}
	return CpResult{
		Src:   pair.src,
		Dst:   pair.target,
		Bytes: copied,
		Comp:  Compensation{Op: "fs_cp", Steps: steps},
	}, nil
}

// copyAny dispatches on the source kind.
func (o *Ops) copyAny(ctx context.Context, pair pathPair) (int64, error) {
	if pair.srcIsDir {
		return o.copyTree(ctx, pair.src, pair.target)
	}
	fi, err := o.root.Lstat(pair.src)
	if err != nil {
		return 0, ioError("lstat", pair.src, err)
	}
	return o.copyOne(ctx, pair.src, pair.target, fi)
}

// copyOne copies one non-directory entry, preserving mode and, for a symlink, the
// link target rather than its referent. The caller has already authorised both paths.
func (o *Ops) copyOne(ctx context.Context, src, dst string, fi os.FileInfo) (int64, error) {
	if err := ctx.Err(); err != nil {
		return 0, newError(CodeCanceled, "operation cancelled")
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return 0, o.copySymlink(src, dst)
	}
	data, err := o.root.ReadFile(src)
	if err != nil {
		return 0, ioError("read", src, err)
	}
	if err := o.writeFileAtomic(ctx, dst, data, fi.Mode().Perm()); err != nil {
		return 0, err
	}
	return int64(len(data)), nil
}

// copySymlink recreates a link. It removes the destination first because link
// creation is not a replace on every platform, and the caller has already recorded
// any clobbered file's bytes.
func (o *Ops) copySymlink(src, dst string) error {
	target, err := o.root.Readlink(src)
	if err != nil {
		return ioError("readlink", src, err)
	}
	if err := o.root.Remove(dst); err != nil && !isNotExist(err) {
		return ioError("remove before symlink", dst, err)
	}
	if err := o.root.Symlink(target, dst); err != nil {
		return ioError("symlink", dst, err)
	}
	return nil
}
