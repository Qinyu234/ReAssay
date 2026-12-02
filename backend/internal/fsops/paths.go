package fsops

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"strings"
)

func guardError(op, rel string, err error) error {
	if err == nil {
		return nil
	}
	if e, ok := AsError(err); ok {
		return e
	}
	return wrapErrorf(CodePathRejected, err, "%s rejected path %q", op, rel).
		withDetail("path", rel)
}

// SAFETY: the returned name is the sole input to every Root call; refusing here is

func (o *Ops) clean(op, rel string) (string, error) {
	name, err := o.guard.Clean(rel)
	if err != nil {
		return "", guardError(op, rel, err)
	}
	if name == "" {
		return "", newErrorf(CodePathRejected, "%s rejected empty path", op).
			withDetail("path", rel)
	}
	return name, nil
}

func (o *Ops) openRead(ctx context.Context, rel string) (*os.File, string, error) {
	name, err := o.clean("read", rel)
	if err != nil {
		return nil, "", err
	}
	if err := o.gateCheck(ctx, ActionRead, name); err != nil {
		return nil, name, err
	}
	f, err := o.root.Open(name)
	if err != nil {
		return nil, name, classifyOpen("open", name, err)
	}
	return f, name, nil
}

func (o *Ops) gateWriteTarget(ctx context.Context, op, rel string) (string, error) {
	name, err := o.clean(op, rel)
	if err != nil {
		return "", err
	}
	if err := o.gateCheck(ctx, ActionWrite, name); err != nil {
		return "", err
	}
	return name, nil
}

func isNotExist(err error) bool {
	return errors.Is(err, fs.ErrNotExist)
}

func isExist(err error) bool {
	return errors.Is(err, fs.ErrExist)
}

func classifyOpen(op, name string, err error) error {
	if isNotExist(err) {
		return wrapErrorf(CodeNotFound, err, "%s %q: no such file", op, name).
			withDetail("path", name)
	}
	if errors.Is(err, fs.ErrInvalid) {
		return wrapErrorf(CodePathRejected, err, "%s %q: invalid path", op, name).
			withDetail("path", name)
	}
	return ioError(op, name, err)
}

func readCapped(r io.Reader, limit int64) ([]byte, bool, error) {
	if limit < 0 {

		panic("fsops: readCapped called with a negative limit")
	}
	buf := make([]byte, 0, min(limit, ioInitialCapBytes))
	chunk := make([]byte, ioChunkBytes)
	var total int64
	for {
		n, err := r.Read(chunk)
		if n > 0 {
			remain := limit - total
			if int64(n) > remain {
				return append(buf, chunk[:remain]...), true, nil
			}
			buf = append(buf, chunk[:n]...)
			total += int64(n)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return buf, false, nil
			}
			return buf, false, err
		}
	}
}

func splitDirBase(name string) (dir, base string) {
	i := strings.LastIndexByte(name, '/')
	if i < 0 {
		return "", name
	}
	return name[:i], name[i+1:]
}

func joinName(dir, base string) string {
	if dir == "" {
		return base
	}
	return dir + "/" + base
}

func walkDirs(name string) []string {
	var out []string
	for i := 0; i < len(name); i++ {
		if name[i] == '/' {
			out = append(out, name[:i])
		}
	}
	return out
}

func pathComponents(name string) []string {
	var out []string
	start := 0
	for i := 0; i < len(name); i++ {
		if name[i] == '/' {
			out = append(out, name[start:i])
			start = i + 1
		}
	}
	return append(out, name[start:])
}
