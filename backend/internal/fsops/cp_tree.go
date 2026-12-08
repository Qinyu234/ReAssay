package fsops

import (
	"context"
	"os"
)

func (o *Ops) copyTree(ctx context.Context, src, dst string) (int64, error) {
	var total int64
	if err := o.copyDirInto(ctx, src, dst, 0, &total); err != nil {
		return 0, err
	}
	return total, nil
}

func (o *Ops) copyDirInto(ctx context.Context, from, to string, depth int, total *int64) error {
	if err := ctx.Err(); err != nil {
		return newError(CodeCanceled, "operation cancelled")
	}
	if depth > CpMaxDepth {
		return newErrorf(CodeOutputTooLarge,
			"copy tree exceeds depth %d at %q", CpMaxDepth, from).
			withDetail("path", from)
	}
	fi, err := o.root.Lstat(from)
	if err != nil {
		return ioError("lstat", from, err)
	}
	if err := o.gateCheck(ctx, ActionWrite, to); err != nil {
		return err
	}
	if err := o.root.MkdirAll(to, fi.Mode().Perm()); err != nil && !isExist(err) {
		return ioError("mkdir", to, err)
	}
	ents, err := o.root.ReadDir(from)
	if err != nil {
		return ioError("read_dir", from, err)
	}
	for _, e := range ents {
		if err := o.copyEntry(ctx, from, to, e, depth, total); err != nil {
			return err
		}
	}
	return nil
}

func (o *Ops) copyEntry(ctx context.Context, from, to string, e os.DirEntry, depth int, total *int64) error {
	info, err := e.Info()
	if err != nil {
		return nil
	}
	cfrom := joinName(from, e.Name())
	cto := joinName(to, e.Name())
	if err := o.gateCheck(ctx, ActionRead, cfrom); err != nil {
		return err
	}
	if e.IsDir() {
		return o.copyDirInto(ctx, cfrom, cto, depth+1, total)
	}
	if err := o.gateCheck(ctx, ActionWrite, cto); err != nil {
		return err
	}
	n, err := o.copyOne(ctx, cfrom, cto, info)
	if err != nil {
		return err
	}
	*total += n
	return nil
}
