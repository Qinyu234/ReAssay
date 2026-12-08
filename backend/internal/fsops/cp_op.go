package fsops

import (
	"context"
	"os"
)

type CpArgs struct {
	Src        string `json:"src"`
	Dst        string `json:"dst"`
	BaseSnapID string `json:"base_snap_id,omitempty"`

	Recursive bool `json:"recursive,omitempty"`

	Overwrite bool `json:"overwrite,omitempty"`
}

type CpResult struct {
	Src   string       `json:"src"`
	Dst   string       `json:"dst"`
	Bytes int64        `json:"bytes"`
	Comp  Compensation `json:"-"`
}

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
