package fsops

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"strings"
)

// guardError normalises a Guard refusal onto ErrPathRejected. The Guard's own
// message is preserved as the wrapped cause; securepath's Error type is a sibling
// package we may not import, so the kind is carried as text rather than rebuilt
// into a typed error.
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

// clean validates a caller-supplied path and returns its canonical form. This is
// the only way a path enters an operator.
//
// SAFETY: the returned name is the sole input to every Root call; refusing here is
// what keeps a hazard path (ADS, 8.3, `..`, drive letter, UNC, reserved name) from
// reaching the OS.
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

// openRead validates, gates, then opens for reading.
//
// invariant: gate precedes bytes. CheckRead (and the synchronous taint commit it
// performs, authority.md §2) returns before Root.Open is called, and nothing in
// this package buffers content from anywhere but the handle this returns.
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

// gateWriteTarget validates and gates a write target, returning the canonical name.
// It deliberately does not open: writers differ in whether they want O_EXCL, a temp
// file, or a rename target.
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

// isNotExist reports whether err is a missing-path error from any layer.
func isNotExist(err error) bool {
	return errors.Is(err, fs.ErrNotExist)
}

// isExist reports whether err is an already-exists error.
func isExist(err error) bool {
	return errors.Is(err, fs.ErrExist)
}

// classifyOpen maps a Root.Open failure onto this layer's codes. A missing path is
// ErrPathNotFound; a name Root cannot express is ErrPathRejected (the Guard is the
// first line of defence, but Root may still refuse a name, and that refusal must
// not surface as an I/O fault).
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

// readCapped reads at most limit bytes and reports whether more were available. It
// holds at most limit bytes plus one chunk, so a huge file cannot be pulled into
// memory to discover that it was huge.
func readCapped(r io.Reader, limit int64) ([]byte, bool, error) {
	if limit < 0 {
		// invariant: every caller passes a named cap constant; a negative limit is
		// a programming error, not user input.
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

// splitDirBase splits a canonical name into directory and base components without
// touching the OS. filepath is not used because these are Root-relative names: on
// Linux filepath.Split would treat a backslash as a legal filename character, and
// the canonical form has no backslashes anyway.
func splitDirBase(name string) (dir, base string) {
	i := strings.LastIndexByte(name, '/')
	if i < 0 {
		return "", name
	}
	return name[:i], name[i+1:]
}

// joinName joins a directory and base with one forward slash, avoiding a leading
// slash when dir is empty.
func joinName(dir, base string) string {
	if dir == "" {
		return base
	}
	return dir + "/" + base
}

// walkDirs returns the proper ancestors of name, outermost first, excluding the
// name itself: "a/b/c" yields "a", "a/b". Ignore matching evaluates each
// directory's own file on the way down, so it needs exactly this list.
func walkDirs(name string) []string {
	var out []string
	for i := 0; i < len(name); i++ {
		if name[i] == '/' {
			out = append(out, name[:i])
		}
	}
	return out
}

// pathComponents splits a canonical name into its elements.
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
