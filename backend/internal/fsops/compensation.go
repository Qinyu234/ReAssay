package fsops

import (
	"context"
	"os"
)

// StepKind is the closed set of primitive undo operations. Anything that cannot
// be expressed as one of these is not a legal compensation, by construction:
// there is no "partial restore", "merge" or "truncate in place" kind, so no
// operator can smuggle in an undo that is only approximately inverse
// (docs/research/filesystem_tools.md item 20).
type StepKind string

const (
	// StepRebindPath makes Path name the given CAS blob again, or name nothing
	// when Digest is empty. It is the inverse of "the file's content changed"
	// (Tee, Sed, Rm) and of "the file was created" (Digest == "").
	StepRebindPath StepKind = "rebind_path"
	// StepMovePath renames To back to From. It is the inverse of a pure rename
	// (Mv with no clobber).
	StepMovePath StepKind = "move_path"
	// StepRemoveTree deletes Path and everything below it. It is the inverse of
	// a creation (Cp of a directory, and of a new file when a rebind to the
	// empty digest is not expressive enough).
	StepRemoveTree StepKind = "remove_tree"
	// StepMakeDir re-creates an empty directory at Path with Mode. It is the
	// inverse of fs_rmdir. It restores existence, name and mode -- the
	// properties this system models -- and deliberately claims no more: a
	// fabricated ACL/ownership restore is exactly the "approximate undo" the
	// primitive set exists to forbid.
	StepMakeDir StepKind = "make_dir"
	// StepSymlink re-creates a symbolic link at Path pointing at Target. It is
	// the inverse of removing a symlink, which cannot be expressed as a content
	// rebind without turning the link into a regular file.
	StepSymlink StepKind = "symlink"
)

// Step is one undo primitive. Fields not used by the step's kind are empty.
type Step struct {
	Kind   StepKind `json:"kind"`
	Path   string   `json:"path,omitempty"`
	Digest string   `json:"digest,omitempty"`
	From   string   `json:"from,omitempty"`
	To     string   `json:"to,omitempty"`
	// Mode is the permission bits for StepMakeDir.
	Mode uint32 `json:"mode,omitempty"`
	// Target is the link target for StepSymlink.
	Target string `json:"target,omitempty"`
}

// Compensation is the ordered undo script for one operator invocation. Applying
// the steps in slice order, against a tree that is otherwise untouched since the
// operator ran, must restore the tree byte for byte -- that is the property the
// operator tests assert by re-walking the fixture.
//
// The record is deliberately declarative rather than a closure: it is persisted
// in tx_log, and eh.rollback_to turns it back into effects later, possibly
// after a restart, when no in-memory state from this call survives.
type Compensation struct {
	// Op is the operator that produced this record ("fs_mv"), for audit.
	Op string `json:"op"`
	// Steps are applied in order.
	Steps []Step `json:"steps"`
	// Irreversible is true when the operator could not describe a complete
	// inverse. No operator in this package sets it; it exists so a future
	// Tier-3 operator cannot silently claim reversibility.
	Irreversible bool `json:"irreversible,omitempty"`
}

// empty reports whether there is nothing to undo (a read-only operator).
func (c Compensation) empty() bool { return len(c.Steps) == 0 }

// Apply performs the compensation against root, gated as writes. It is used by
// eh.rollback_to at integration and by the inverse-equality tests, which is
// deliberate: the tests exercise the same code path production uses instead of
// a test-only reimplementation that could drift.
//
// Ordering within Apply: every path is re-cleaned through the Guard (a
// compensation record is persisted data, so it is treated as untrusted input),
// then gated, then applied. Steps are applied in order; the first failure stops
// the script and is returned.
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
		// Inverse of a creation: the path must end up naming nothing.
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
	// The link target is written verbatim. Root confines resolution of the link
	// itself, so an absolute target cannot escape the mount: it simply becomes a
	// link the walker will never follow (see Grep's link policy).
	if err := o.root.Symlink(st.Target, name); err != nil {
		return ioError("compensation symlink", name, err)
	}
	return nil
}
