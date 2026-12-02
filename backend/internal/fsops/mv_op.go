package fsops

import "context"

// MvArgs is fs_mv. The POSIX destination rules are resolved by the operator, not by
// the caller.
type MvArgs struct {
	Src        string `json:"src"`
	Dst        string `json:"dst"`
	BaseSnapID string `json:"base_snap_id,omitempty"`
	// Overwrite permits replacing an existing dst file (mv -f). It never permits
	// merging into an existing directory.
	Overwrite bool `json:"overwrite,omitempty"`
}

// MvResult reports the resolved destination and the compensation.
type MvResult struct {
	Src  string       `json:"src"`
	Dst  string       `json:"dst"`
	Comp Compensation `json:"-"`
}

// Mv moves a file or directory, implementing the POSIX edge cases from research
// item 20 (see resolvePair for the rule table).
//
// # Exact inverse
//
// Nothing here copies or rewrites bytes: the payload move is Root.Rename, so the
// inverse is the same rename in the other direction, plus -- when the target file was
// clobbered -- a rebind of the target to its pre-image blob. Hence one step for the
// plain case and two for the clobber case.
//
// A cross-device rename is refused rather than decomposed: a copy-plus-unlink is two
// compensable operations and must be recorded as such by the caller, not smuggled
// into one record.
func (o *Ops) Mv(ctx context.Context, args MvArgs) (MvResult, error) {
	req := pairRequest{
		ctx:          ctx,
		op:           opNameMove,
		srcArg:       args.Src,
		dstArg:       args.Dst,
		overwrite:    args.Overwrite,
		srcMustBeDir: hasTrailingSlash(args.Src),
		dstMustBeDir: hasTrailingSlash(args.Dst),
	}
	pair, err := o.resolvePair(req)
	if err != nil {
		return MvResult{}, err
	}
	// Both names were authorised inside resolvePair, before any pre-state read.
	steps := make([]Step, 0, 2)
	if pair.clobber {
		step, err := o.clobberStep(pair.target)
		if err != nil {
			return MvResult{}, err
		}
		steps = append(steps, step)
		if err := o.root.Remove(pair.target); err != nil {
			return MvResult{}, ioError("remove clobbered target", pair.target, err)
		}
	}
	if err := o.root.Rename(pair.src, pair.target); err != nil {
		return MvResult{}, classifyRename(pair.src, pair.target, err)
	}
	// Order matters and is the reverse of application: undo the rename first (moving the
	// content back to src and freeing target), then rebind the clobbered file at target.
	// Reversing these would let the rename overwrite the restored file.
	steps = append(steps, Step{Kind: StepMovePath, From: pair.target, To: pair.src})
	return MvResult{
		Src:  pair.src,
		Dst:  pair.target,
		Comp: Compensation{Op: "fs_mv", Steps: undoOrder(steps)},
	}, nil
}

// undoOrder reverses a step list. Compensation steps must be applied in the reverse order of
// the effects they undo, so that each step sees the state its forward counterpart produced.
func undoOrder(steps []Step) []Step {
	out := make([]Step, len(steps))
	for i, s := range steps {
		out[len(steps)-1-i] = s
	}
	return out
}

// classifyRename maps a Rename failure.
func classifyRename(src, target string, err error) error {
	switch {
	case isCrossDevice(err):
		return wrapErrorf(CodeCrossDevice, err,
			"mv %q -> %q crosses a device; compose fs_cp + fs_rm instead", src, target).
			withDetail("path", target)
	case isExist(err) || isNotEmpty(err):
		return wrapErrorf(CodeExists, err,
			"mv %q -> %q: destination is not replaceable", src, target).
			withDetail("path", target)
	default:
		return ioError("rename", src, err)
	}
}
