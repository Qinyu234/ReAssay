package fsops

import (
	"context"
	"os"
	"sort"
)

// CatArgs is the fs_cat request after JSON decode (schema_and_contracts.md §3).
type CatArgs struct {
	// Path is the mount-relative path as the caller wrote it. Untrusted.
	Path string `json:"path"`
	// BaseSnapID is the caller's read snapshot. The Gate verifies it (the PDP
	// checks snapshots.wp_id against grant.wp_scopes and branch reachability,
	// schema_and_contracts.md §2.3); this layer only carries it to the Gate.
	BaseSnapID string `json:"base_snap_id,omitempty"`
}

// CatResult is the fs_cat wire shape; the mapper base64-encodes Content.
type CatResult struct {
	Content   []byte `json:"-"`
	Truncated bool   `json:"truncated"`
}

// Cat reads a file, capped at CatMaxBytes.
//
// invariant: gate precedes bytes. There is exactly one openRead call below and
// nothing reads from its handle before it returns, so a failed CheckRead cannot
// leak a byte.
func (o *Ops) Cat(ctx context.Context, args CatArgs) (CatResult, error) {
	f, name, err := o.openRead(ctx, args.Path)
	if err != nil {
		return CatResult{}, err
	}
	defer f.Close()
	data, truncated, err := readCapped(f, CatMaxBytes)
	if err != nil {
		return CatResult{}, ioError("read", name, err)
	}
	return CatResult{Content: data, Truncated: truncated}, nil
}

// LsArgs is the fs_ls request.
type LsArgs struct {
	Path string `json:"path"`
}

// LsEntry is one directory entry. Name is the on-disk name; the canonical child
// path is Dir + "/" + Name.
type LsEntry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
	Mode  uint32 `json:"mode"`
}

// LsResult carries the entries plus a truncation flag.
type LsResult struct {
	Entries   []LsEntry `json:"entries"`
	Truncated bool      `json:"truncated"`
}

// Ls lists a directory.
//
// A listing is a ContentRead (filesystem.md §4 class 0), so CheckRead is called
// once for the directory name before ReadDir. Child metadata comes from that same
// ReadDir result: no per-child Gate call, because the listing reads no child
// content and a per-child call would make gate cost proportional to directory size.
func (o *Ops) Ls(ctx context.Context, args LsArgs) (LsResult, error) {
	name, err := o.clean("ls", args.Path)
	if err != nil {
		return LsResult{}, err
	}
	if err := o.gateCheck(ctx, ActionRead, name); err != nil {
		return LsResult{}, err
	}
	ents, err := o.root.ReadDir(name)
	if err != nil {
		return LsResult{}, classifyReadDir(name, err, o.root)
	}
	return buildLsResult(ents), nil
}

// classifyReadDir maps a ReadDir failure. A non-directory is distinguished first: on
// Windows a directory-listing failure for a regular file can surface as a missing-file
// error, so trusting isNotExist alone would report ErrPathNotFound for a file that exists.
func classifyReadDir(name string, err error, root Root) error {
	if fi, statErr := root.Stat(name); statErr == nil && !fi.IsDir() {
		return wrapErrorf(CodeNotDir, err, "ls %q: not a directory", name).
			withDetail("path", name)
	}
	if isNotExist(err) {
		return wrapErrorf(CodeNotFound, err, "ls %q: no such directory", name).
			withDetail("path", name)
	}
	return ioError("ls", name, err)
}

// buildLsResult converts entries to the wire shape, sorted by name for a
// deterministic result, and drops a child that vanished between ReadDir and Info:
// a listing is a snapshot of names, and a concurrent delete is not a caller error.
func buildLsResult(ents []os.DirEntry) LsResult {
	truncated := len(ents) > LsMaxEntries
	if truncated {
		ents = ents[:LsMaxEntries]
	}
	out := make([]LsEntry, 0, len(ents))
	for _, e := range ents {
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, LsEntry{
			Name:  e.Name(),
			IsDir: e.IsDir(),
			Size:  info.Size(),
			Mode:  uint32(info.Mode().Perm()),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return LsResult{Entries: out, Truncated: truncated}
}
