package fsops

import (
	"context"
	"os"
	"path"
)

// pairRequest is the input to the shared POSIX destination resolver.
type pairRequest struct {
	// ctx carries the walk's cancellation and is the context the Gate sees.
	ctx context.Context
	// op is the operator name used in error messages ("mv", "cp").
	op string
	// srcArg and dstArg are the caller's raw arguments, still untrusted.
	srcArg string
	dstArg string
	// overwrite permits replacing an existing destination file.
	overwrite bool
	// srcMustBeDir is set when the caller wrote a trailing slash on src.
	srcMustBeDir bool
	// dstMustBeDir is set when the caller wrote a trailing slash on dst.
	dstMustBeDir bool
}

// pathPair is a resolved src/target pair plus what the target looked like
// beforehand.
type pathPair struct {
	src      string
	target   string
	clobber  bool
	srcIsDir bool
}

// resolvePair applies the POSIX destination rules shared by fs_mv and fs_cp (research
// item 20).
//
// Ordering, and why it is not negotiable: both names are cleaned and *gate-authorised*
// before the first Lstat. Resolution then reads pre-state (does dst exist? is it a
// directory? is the resolved child a directory?) but those reads only ever describe
// paths the Gate has already approved, so a refusal leaks neither existence nor size.
//
// Rules, each with a table-driven test:
//
//   - dst is an existing directory -> target is dst/<basename(src)>; if that entry
//     exists and is a directory, refuse (never merge).
//   - dst is an existing non-directory -> target is dst; clobber when overwrite
//     permits replacing it.
//   - dst does not exist -> target is dst.
//   - a trailing slash requires the named path to be a directory.
//   - src == target -> ErrSameFile, never a silent no-op.
//   - src is an ancestor of target -> ErrDirIntoSubdir, refused before any syscall.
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

// cleanForPair validates a move/copy argument, tolerating one trailing separator because
// the POSIX rules give it meaning ("this must be a directory") rather than treating it as a
// malformed name. The separator is stripped before the Guard sees the path, so the Guard's
// own empty-component rule is not what reports a trailing-slash mistake; the explicit
// trailing-slash rules below do, with the right code.
func (o *Ops) cleanForPair(op, rel string) (string, error) {
	return o.clean(op, trimTrailingSlash(rel))
}

// trimTrailingSlash removes trailing separators without touching the rest of the name.
func trimTrailingSlash(p string) string {
	for len(p) > 1 && (p[len(p)-1] == '/' || p[len(p)-1] == '\\') {
		p = p[:len(p)-1]
	}
	return p
}

// pairTree is the resolved pre-state of a src/dst pair: the two canonical names plus
// what exists at each, read only after both were authorised.
type pairTree struct {
	src      string
	dst      string
	srcIsDir bool
	dstIsDir bool
	dstInfo  os.FileInfo
}

// inspectPair reads the pre-state of both names. Every Root call here follows the
// gatePair above.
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

// finishPair applies the destination rules to a resolved pre-state.
func (o *Ops) finishPair(req pairRequest, tree pairTree) (pathPair, error) {
	var out pathPair
	// Same-name is judged before any destination rule, so "mv a a" reports ErrSameFile
	// rather than the less specific "already exists".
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
	// The resolved child of "dst/<base>" was never authorised as its own name, so it is
	// authorised now -- after the pure resolution decided that it is the target.
	if err := o.gateCheck(req.ctx, ActionWrite, target); err != nil {
		return out, err
	}
	// A recursive copy reads every subtree entry, so their read authorisation is taken
	// here, before any content is touched, rather than lazily during the copy.
	if req.op == opNameCopy && tree.srcIsDir {
		if err := o.gateSubtreeReads(req.ctx, tree.src); err != nil {
			return out, err
		}
	}
	return pathPair{src: tree.src, target: target, clobber: clobber, srcIsDir: tree.srcIsDir}, nil
}

// resolveTarget expands dst per the rules above.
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
		// Replacing a file with a directory is not a rename on either platform: it
		// would be a delete plus a move, which is two compensable operations.
		return "", false, newErrorf(CodeExists,
			"%s %q: cannot replace the file %q with a directory", req.op, tree.src, tree.dst).
			withDetail("path", tree.dst)
	}
	return tree.dst, true, nil
}

// resolveIntoDir resolves the "dst is an existing directory" case.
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
		// Merging into a directory destroys the single-inverse property outright;
		// research item 20 names merge-by-default as the exact failure of every
		// library candidate.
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

// samePath compares two canonical names for identity.
func samePath(a, b string) bool { return a == b }

// clobberStep captures a target's bytes so a compensation can rebind it. It runs
// before the target is unlinked.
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

// gatePair gates both names of a move or copy. The write to src is the disappearance
// of that name; the write to target is its appearance.
func (o *Ops) gatePair(ctx context.Context, src, target string) error {
	if err := o.gateCheck(ctx, ActionWrite, src); err != nil {
		return err
	}
	return o.gateCheck(ctx, ActionWrite, target)
}

// opNameCopy and opNameMove name the two operators that share the pair resolver.
const (
	opNameCopy = "cp"
	opNameMove = "mv"
)

// gateSubtreeReads authorises every entry below dir as a read, depth-first, before any
// content is copied.
//
// Doing it up front rather than lazily is what makes a recursive copy all-or-nothing at the
// authority boundary: a Gate refusal deep in the tree aborts before a single byte has been
// written, so the target never exists in a half-copied state that no Compensation describes.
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
