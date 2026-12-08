package fsops

import (
	"context"
	"os"
)

func (o *Ops) rmTree(ctx context.Context, name string) (RmResult, error) {
	var dirs []Step
	var leaves []Step
	if err := o.walkForRm(ctx, name, &dirs, &leaves); err != nil {
		return RmResult{}, err
	}
	if err := o.root.RemoveAll(name); err != nil {
		return RmResult{}, ioError("remove_all", name, err)
	}
	steps := make([]Step, 0, len(dirs)+len(leaves)+1)
	steps = append(steps, Step{Kind: StepMakeDir, Path: name, Mode: uint32(DefaultDirMode)})
	steps = append(steps, dirs...)
	steps = append(steps, leaves...)
	return RmResult{Path: name, Comp: Compensation{Op: "fs_rm_r", Steps: steps}}, nil
}

func (o *Ops) walkForRm(ctx context.Context, rel string, dirs, leaves *[]Step) error {
	if err := ctx.Err(); err != nil {
		return newError(CodeCanceled, "operation cancelled")
	}
	ents, err := o.root.ReadDir(rel)
	if err != nil {
		return ioError("read_dir", rel, err)
	}
	for _, e := range ents {
		child := joinName(rel, e.Name())
		if e.IsDir() {
			*dirs = append(*dirs, Step{
				Kind: StepMakeDir,
				Path: child,
				Mode: dirMode(e),
			})
			if err := o.walkForRm(ctx, child, dirs, leaves); err != nil {
				return err
			}
			continue
		}
		step, err := o.archiveLeaf(child, e)
		if err != nil {
			return err
		}
		*leaves = append(*leaves, step)
	}
	return nil
}

func (o *Ops) archiveLeaf(child string, e os.DirEntry) (Step, error) {
	if e.Type()&os.ModeSymlink != 0 {
		target, err := o.root.Readlink(child)
		if err != nil {
			return Step{}, ioError("readlink", child, err)
		}
		return Step{Kind: StepSymlink, Path: child, Target: target}, nil
	}
	data, err := o.root.ReadFile(child)
	if err != nil {
		return Step{}, ioError("read", child, err)
	}
	digest, err := o.putPreImage(data)
	if err != nil {
		return Step{}, err
	}
	return Step{Kind: StepRebindPath, Path: child, Digest: digest}, nil
}

func dirMode(e os.DirEntry) uint32 {
	info, err := e.Info()
	if err != nil {
		return uint32(DefaultDirMode)
	}
	return uint32(info.Mode().Perm())
}
