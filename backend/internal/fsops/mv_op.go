package fsops

import "context"

type MvArgs struct {
	Src        string `json:"src"`
	Dst        string `json:"dst"`
	BaseSnapID string `json:"base_snap_id,omitempty"`

	Overwrite bool `json:"overwrite,omitempty"`
}

type MvResult struct {
	Src  string       `json:"src"`
	Dst  string       `json:"dst"`
	Comp Compensation `json:"-"`
}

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

	steps = append(steps, Step{Kind: StepMovePath, From: pair.target, To: pair.src})
	return MvResult{
		Src:  pair.src,
		Dst:  pair.target,
		Comp: Compensation{Op: "fs_mv", Steps: undoOrder(steps)},
	}, nil
}

func undoOrder(steps []Step) []Step {
	out := make([]Step, len(steps))
	for i, s := range steps {
		out[len(steps)-1-i] = s
	}
	return out
}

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
