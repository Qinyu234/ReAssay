package fsops

import (
	"context"
	"os"
)

type TeeFlags struct {
	MustCreate bool `json:"must_create,omitempty"`

	MustExist bool `json:"must_exist,omitempty"`

	Append bool `json:"append,omitempty"`

	Truncate bool `json:"truncate,omitempty"`
}

type TeeArgs struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id,omitempty"`
	Data       []byte `json:"-"`

	Mode  os.FileMode `json:"-"`
	Flags TeeFlags    `json:"flags"`
}

type TeeResult struct {
	Path    string `json:"path"`
	Bytes   int64  `json:"bytes"`
	Created bool   `json:"created"`

	NewDigest string       `json:"new_digest,omitempty"`
	Comp      Compensation `json:"-"`
}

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

type teeTarget struct {
	exists bool
	pre    []byte
	mode   os.FileMode
}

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

		mode = fi.Mode().Perm()
	}
	return teeTarget{exists: true, pre: pre, mode: mode}, nil
}

func resolveTeePost(pre []byte, args TeeArgs) ([]byte, error) {
	switch {
	case args.Flags.Truncate:
		return nil, nil
	case args.Flags.Append:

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
