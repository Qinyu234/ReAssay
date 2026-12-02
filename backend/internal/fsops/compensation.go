package fsops

import (
	"context"
	"os"
)

type StepKind string

const (
	StepRebindPath StepKind = "rebind_path"

	StepMovePath StepKind = "move_path"

	StepRemoveTree StepKind = "remove_tree"

	StepMakeDir StepKind = "make_dir"

	StepSymlink StepKind = "symlink"
)

type Step struct {
	Kind   StepKind `json:"kind"`
	Path   string   `json:"path,omitempty"`
	Digest string   `json:"digest,omitempty"`
	From   string   `json:"from,omitempty"`
	To     string   `json:"to,omitempty"`

	Mode uint32 `json:"mode,omitempty"`

	Target string `json:"target,omitempty"`
}

type Compensation struct {
	Op string `json:"op"`

	Steps []Step `json:"steps"`

	Irreversible bool `json:"irreversible,omitempty"`
}

func (o *Ops) Apply(ctx context.Context, c Compensation) error {
	if c.Irreversible {
		return newError(CodeTierGated, "compensation marked irreversible")
	}
	for _, st := range c.Steps {
		if err := o.applyStep(ctx, st); err != nil {
			return err
		}
	}
	return nil
}

func (o *Ops) applyStep(ctx context.Context, st Step) error {
	switch st.Kind {
	case StepRebindPath:
		return o.applyRebind(ctx, st)
	case StepMovePath:
		return o.applyMove(ctx, st)
	case StepRemoveTree:
		return o.applyRemoveTree(ctx, st)
	case StepMakeDir:
		return o.applyMakeDir(ctx, st)
	case StepSymlink:
		return o.applySymlink(ctx, st)
	default:
		return newErrorf(CodeInternal, "unknown compensation step %q", st.Kind)
	}
}

func (o *Ops) applyRebind(ctx context.Context, st Step) error {
	name, err := o.guard.Clean(st.Path)
	if err != nil {
		return guardError("compensation", st.Path, err)
	}
	if err := o.gateCheck(ctx, ActionWrite, name); err != nil {
		return err
	}
	if st.Digest == "" {

		if err := o.root.Remove(name); err != nil && !isNotExist(err) {
			return ioError("compensation remove", name, err)
		}
		return nil
	}
	if o.blobs == nil {
		return newError(CodeInternal, "compensation needs a BlobStore")
	}
	data, err := o.blobs.Get(st.Digest)
	if err != nil {
		return wrapErrorf(CodeIOFailure, err, "compensation blob %q", st.Digest)
	}
	return o.writeFileAtomic(ctx, name, data, DefaultFileMode)
}

func (o *Ops) applyMove(ctx context.Context, st Step) error {
	from, err := o.guard.Clean(st.From)
	if err != nil {
		return guardError("compensation", st.From, err)
	}
	to, err := o.guard.Clean(st.To)
	if err != nil {
		return guardError("compensation", st.To, err)
	}
	if err := o.gateCheck(ctx, ActionWrite, from); err != nil {
		return err
	}
	if err := o.gateCheck(ctx, ActionWrite, to); err != nil {
		return err
	}
	if err := o.root.Rename(from, to); err != nil {
		return ioError("compensation rename", from, err)
	}
	return nil
}

func (o *Ops) applyRemoveTree(ctx context.Context, st Step) error {
	name, err := o.guard.Clean(st.Path)
	if err != nil {
		return guardError("compensation", st.Path, err)
	}
	if err := o.gateCheck(ctx, ActionWrite, name); err != nil {
		return err
	}
	if err := o.root.RemoveAll(name); err != nil && !isNotExist(err) {
		return ioError("compensation remove_all", name, err)
	}
	return nil
}

func (o *Ops) applyMakeDir(ctx context.Context, st Step) error {
	name, err := o.guard.Clean(st.Path)
	if err != nil {
		return guardError("compensation", st.Path, err)
	}
	if err := o.gateCheck(ctx, ActionWrite, name); err != nil {
		return err
	}
	mode := os.FileMode(st.Mode)
	if mode == 0 {
		mode = 0o755
	}
	if err := o.root.MkdirAll(name, mode); err != nil && !isExist(err) {
		return ioError("compensation mkdir", name, err)
	}
	return nil
}

func (o *Ops) applySymlink(ctx context.Context, st Step) error {
	name, err := o.guard.Clean(st.Path)
	if err != nil {
		return guardError("compensation", st.Path, err)
	}
	if err := o.gateCheck(ctx, ActionWrite, name); err != nil {
		return err
	}

	if err := o.root.Symlink(st.Target, name); err != nil {
		return ioError("compensation symlink", name, err)
	}
	return nil
}
