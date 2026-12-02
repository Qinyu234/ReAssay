package fsops

import (
	"context"
	"os"
)

// TeeFlags is the closed set of fs_tee pre-state switches. They are named rather
// than exposed as raw os flags so the operator cannot be handed O_RDWR or an
// O_APPEND|O_CREATE|O_TRUNC|O_EXCL combination the contract does not describe.
type TeeFlags struct {
	// MustCreate refuses when the path already exists.
	MustCreate bool `json:"must_create,omitempty"`
	// MustExist refuses when the path does not exist.
	MustExist bool `json:"must_exist,omitempty"`
	// Append concatenates onto the existing content.
	Append bool `json:"append,omitempty"`
	// Truncate replaces the content with nothing (ignores Data).
	Truncate bool `json:"truncate,omitempty"`
}

// TeeArgs is the fs_tee request: create, overwrite, append and truncate are one
// operator because they differ only in the pre-state they accept
// (filesystem.md §2).
type TeeArgs struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id,omitempty"`
	Data       []byte `json:"-"`
	// Mode is the permission for a created file; 0 means DefaultFileMode.
	Mode  os.FileMode `json:"-"`
	Flags TeeFlags    `json:"flags"`
}

// TeeResult reports the post-state and the compensation.
type TeeResult struct {
	Path    string `json:"path"`
	Bytes   int64  `json:"bytes"`
	Created bool   `json:"created"`
	// NewDigest is the post-image blob.
	NewDigest string       `json:"new_digest,omitempty"`
	Comp      Compensation `json:"-"`
}

// Tee writes a file atomically.
//
// # Why append and truncate are not raw flags
//
// Both are a read-modify-write of the whole file followed by one atomic replace.
// Appending with O_APPEND would leave no pre-image, and truncating in place would
// destroy it; in both cases the compensation record could not be written (research
// item 20: an in-place truncate "destroys the ability to write that compensation
// record"). The extra read on append is irrelevant beside the CAS write the record
// needs anyway.
//
// invariant: Gate -> read pre-image -> CAS put(pre) -> CAS put(post) -> atomic host
// write. Exactly one CheckWrite is made, before any mutation.
func (o *Ops) Tee(ctx context.Context, args TeeArgs) (TeeResult, error) {
	if err := validateTeeFlags(args.Flags); err != nil {
		return TeeResult{}, err
	}
	name, err := o.gateWriteTarget(ctx, "tee", args.Path)
	if err != nil {
		return TeeResult{}, err
	}
	state, err := o.inspectTeeTarget(name, args)
	if err != nil {
		return TeeResult{}, err
	}
	post, err := resolveTeePost(state.pre, args)
	if err != nil {
		return TeeResult{}, err
	}
	preDigest, postDigest, err := o.storeTeeBlobs(state, post)
	if err != nil {
		return TeeResult{}, err
	}
	if err := o.writeFileAtomic(ctx, name, post, state.mode); err != nil {
		return TeeResult{}, err
	}
	return TeeResult{
		Path:      name,
		Bytes:     int64(len(post)),
		Created:   !state.exists,
		NewDigest: postDigest,
		Comp: Compensation{
			Op:    "fs_tee",
			Steps: []Step{{Kind: StepRebindPath, Path: name, Digest: preDigest}},
		},
	}, nil
}

// teeTarget is the observed pre-state of a Tee destination.
type teeTarget struct {
	exists bool
	pre    []byte
	mode   os.FileMode
}

// inspectTeeTarget stats and (if present) reads the destination, enforcing the
// pre-state contract. It runs after the Gate and before any mutation.
func (o *Ops) inspectTeeTarget(name string, args TeeArgs) (teeTarget, error) {
	mode := args.Mode
	if mode == 0 {
		mode = DefaultFileMode
	}
	fi, statErr := o.root.Stat(name)
	if statErr != nil {
		if !isNotExist(statErr) {
			return teeTarget{}, ioError("stat", name, statErr)
		}
		if args.Flags.MustExist {
			return teeTarget{}, wrapErrorf(CodeNotFound, statErr, "tee %q: no such file", name).
				withDetail("path", name)
		}
		return teeTarget{exists: false, mode: mode}, nil
	}
	if fi.IsDir() {
		return teeTarget{}, newErrorf(CodeIsDir, "tee %q: is a directory", name).
			withDetail("path", name)
	}
	if args.Flags.MustCreate {
		return teeTarget{}, newErrorf(CodeExists, "tee %q: already exists", name).
			withDetail("path", name)
	}
	pre, err := o.root.ReadFile(name)
	if err != nil {
		return teeTarget{}, ioError("read pre-image", name, err)
	}
	if args.Mode == 0 && fi.Mode().Perm() != 0 {
		// Preserve the existing mode rather than resetting to the default: a rewrite
		// must not lose +x.
		mode = fi.Mode().Perm()
	}
	return teeTarget{exists: true, pre: pre, mode: mode}, nil
}

// resolveTeePost computes the post-image bytes from the pre-image and the flags.
func resolveTeePost(pre []byte, args TeeArgs) ([]byte, error) {
	switch {
	case args.Flags.Truncate:
		return nil, nil
	case args.Flags.Append:
		// The caller's bytes must all land or none: a partial append is not an
		// append.
		if int64(len(pre))+int64(len(args.Data)) > TeeMaxFileBytes {
			return nil, newErrorf(CodeOutputTooLarge,
				"tee append would exceed %d bytes", TeeMaxFileBytes).
				withDetail("max_bytes", TeeMaxFileBytes)
		}
		post := make([]byte, 0, len(pre)+len(args.Data))
		return append(append(post, pre...), args.Data...), nil
	default:
		if int64(len(args.Data)) > TeeMaxFileBytes {
			return nil, newErrorf(CodeOutputTooLarge,
				"tee payload of %d bytes exceeds %d", len(args.Data), TeeMaxFileBytes).
				withDetail("max_bytes", TeeMaxFileBytes)
		}
		return args.Data, nil
	}
}

// storeTeeBlobs writes the pre-image (when there is one) and the post-image to the
// CAS, returning their digests.
func (o *Ops) storeTeeBlobs(state teeTarget, post []byte) (preDigest, postDigest string, err error) {
	if state.exists {
		preDigest, err = o.putPreImage(state.pre)
		if err != nil {
			return "", "", err
		}
	}
	postDigest, err = o.putPreImage(post)
	if err != nil {
		return "", "", err
	}
	return preDigest, postDigest, nil
}

// validateTeeFlags refuses contradictory or ambiguous pre-state requests. Every
// combination that survives is reachable in a test.
func validateTeeFlags(f TeeFlags) error {
	if f.MustCreate && f.MustExist {
		return newError(CodeInvalidArg, "must_create and must_exist are exclusive")
	}
	if f.MustCreate && f.Append {
		return newError(CodeInvalidArg, "append requires an existing file; must_create forbids it")
	}
	if f.MustCreate && f.Truncate {
		return newError(CodeInvalidArg,
			"must_create with truncate is ambiguous; use must_create with empty data")
	}
	if f.Append && f.Truncate {
		return newError(CodeInvalidArg, "append and truncate are exclusive")
	}
	return nil
}
