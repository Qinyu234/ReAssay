package fsops

import (
	"context"
	"os"
	"path"
)

type pairRequest struct {
	ctx context.Context

	op string

	srcArg string
	dstArg string

	overwrite bool

	srcMustBeDir bool

	dstMustBeDir bool
}

type pathPair struct {
	src      string
	target   string
	clobber  bool
	srcIsDir bool
}

func (o *Ops) resolvePair(req pairRequest) (pathPair, error) {
	var out pathPair
	src, err := o.cleanForPair(req.op+" src", req.srcArg)
	if err != nil {
		return out, err
	}
	dst, err := o.cleanForPair(req.op+" dst", req.dstArg)
	if err != nil {
		return out, err
	}
	if err := o.gatePair(req.ctx, src, dst); err != nil {
		return out, err
	}
	tree, err := o.inspectPair(req, src, dst)
	if err != nil {
		return out, err
	}
	return o.finishPair(req, tree)
}

func (o *Ops) cleanForPair(op, rel string) (string, error) {
	return o.clean(op, trimTrailingSlash(rel))
}

func trimTrailingSlash(p string) string {
	for len(p) > 1 && (p[len(p)-1] == '/' || p[len(p)-1] == '\\') {
		p = p[:len(p)-1]
	}
	return p
}

type pairTree struct {
	src      string
	dst      string
	srcIsDir bool
	dstIsDir bool
	dstInfo  os.FileInfo
}

func (o *Ops) inspectPair(req pairRequest, src, dst string) (pairTree, error) {
	var tree pairTree
	srcInfo, err := o.root.Lstat(src)
	if err != nil {
		if isNotExist(err) {
			return tree, wrapErrorf(CodeNotFound, err, "%s %q: no such file", req.op, src).
				withDetail("path", src)
		}
		return tree, ioError("lstat src", src, err)
	}
	if req.srcMustBeDir && !srcInfo.IsDir() {
		return tree, newErrorf(CodeTrailingSlash,
			"%s %q: trailing slash requires a directory", req.op, src).
			withDetail("path", src)
	}
	dstInfo, dstErr := o.root.Lstat(dst)
	switch {
	case dstErr == nil:
	case isNotExist(dstErr):
		dstInfo = nil
	default:
		return tree, ioError("lstat dst", dst, dstErr)
	}
	return pairTree{
		src:      src,
		dst:      dst,
		srcIsDir: srcInfo.IsDir(),
		dstIsDir: dstInfo != nil && dstInfo.IsDir(),
		dstInfo:  dstInfo,
	}, nil
}

func (o *Ops) finishPair(req pairRequest, tree pairTree) (pathPair, error) {
	var out pathPair

	if samePath(tree.src, tree.dst) {
		return out, newErrorf(CodeSameFile, "%s %q: source and destination are the same", req.op, tree.src).
			withDetail("path", tree.src)
	}
	if req.dstMustBeDir && !tree.dstIsDir {
		return out, newErrorf(CodeTrailingSlash,
			"%s %q: trailing slash requires an existing directory", req.op, tree.dst).
			withDetail("path", tree.dst)
	}
	target, clobber, err := o.resolveTarget(req, tree)
	if err != nil {
		return out, err
	}
	if samePath(tree.src, target) {
		return out, newErrorf(CodeSameFile, "%s %q: source and destination are the same", req.op, tree.src).
			withDetail("path", tree.src)
	}
	if tree.srcIsDir && isAncestor(tree.src, target) {
		return out, newErrorf(CodeDirIntoSubdir,
			"%s %q: cannot move a directory into itself (%q)", req.op, tree.src, target).
			withDetail("path", target)
	}

	if err := o.gateCheck(req.ctx, ActionWrite, target); err != nil {
		return out, err
	}

	if req.op == opNameCopy && tree.srcIsDir {
		if err := o.gateSubtreeReads(req.ctx, tree.src); err != nil {
			return out, err
		}
	}
	return pathPair{src: tree.src, target: target, clobber: clobber, srcIsDir: tree.srcIsDir}, nil
}

func (o *Ops) resolveTarget(req pairRequest, tree pairTree) (string, bool, error) {
	if tree.dstIsDir {
		return o.resolveIntoDir(req, tree)
	}
	if tree.dstInfo == nil {
		return tree.dst, false, nil
	}
	if !req.overwrite {
		return "", false, newErrorf(CodeExists,
			"%s %q: %q exists (overwrite not permitted)", req.op, tree.src, tree.dst).
			withDetail("path", tree.dst)
	}
	if tree.srcIsDir {

		return "", false, newErrorf(CodeExists,
			"%s %q: cannot replace the file %q with a directory", req.op, tree.src, tree.dst).
			withDetail("path", tree.dst)
	}
	return tree.dst, true, nil
}

func (o *Ops) resolveIntoDir(req pairRequest, tree pairTree) (string, bool, error) {
	target := joinName(tree.dst, path.Base(tree.src))
	if err := o.gateCheck(req.ctx, ActionWrite, target); err != nil {
		return "", false, err
	}
	ti, terr := o.root.Lstat(target)
	if terr != nil {
		if isNotExist(terr) {
			return target, false, nil
		}
		return "", false, ioError("lstat target", target, terr)
	}
	if ti.IsDir() {

		return "", false, newErrorf(CodeExists,
			"%s %q: target directory %q already exists (merge is not supported)",
			req.op, tree.src, target).withDetail("path", target)
	}
	if !req.overwrite {
		return "", false, newErrorf(CodeExists,
			"%s %q: %q exists (overwrite not permitted)", req.op, tree.src, target).
			withDetail("path", target)
	}
	return target, true, nil
}

func samePath(a, b string) bool { return a == b }

func (o *Ops) clobberStep(target string) (Step, error) {
	prior, err := o.root.ReadFile(target)
	if err != nil {
		return Step{}, ioError("read clobbered target", target, err)
	}
	digest, err := o.putPreImage(prior)
	if err != nil {
		return Step{}, err
	}
	return Step{Kind: StepRebindPath, Path: target, Digest: digest}, nil
}

func (o *Ops) gatePair(ctx context.Context, src, target string) error {
	if err := o.gateCheck(ctx, ActionWrite, src); err != nil {
		return err
	}
	return o.gateCheck(ctx, ActionWrite, target)
}

const (
	opNameCopy = "cp"
	opNameMove = "mv"
)

func (o *Ops) gateSubtreeReads(ctx context.Context, dir string) error {
	ents, err := o.root.ReadDir(dir)
	if err != nil {
		return ioError("read_dir", dir, err)
	}
	for _, e := range ents {
		child := joinName(dir, e.Name())
		if err := o.gateCheck(ctx, ActionRead, child); err != nil {
			return err
		}
		if e.IsDir() {
			if err := o.gateSubtreeReads(ctx, child); err != nil {
				return err
			}
		}
	}
	return nil
}
