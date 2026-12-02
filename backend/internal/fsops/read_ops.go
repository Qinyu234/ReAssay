package fsops

import (
	"context"
	"os"
	"sort"
)

type CatArgs struct {
	Path string `json:"path"`

	BaseSnapID string `json:"base_snap_id,omitempty"`
}

type CatResult struct {
	Content   []byte `json:"-"`
	Truncated bool   `json:"truncated"`
}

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

type LsArgs struct {
	Path string `json:"path"`
}

type LsEntry struct {
	Name  string `json:"name"`
	IsDir bool   `json:"is_dir"`
	Size  int64  `json:"size"`
	Mode  uint32 `json:"mode"`
}

type LsResult struct {
	Entries   []LsEntry `json:"entries"`
	Truncated bool      `json:"truncated"`
}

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
