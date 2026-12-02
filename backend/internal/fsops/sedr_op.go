package fsops

import (
	"bytes"
	"context"
	"errors"
	"io"
)

// SedRArgs is the fs_sed_r request (api_contract.md §1.5).
type SedRArgs struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id,omitempty"`
	// StartLine and EndLine are 1-based and inclusive, like `sed -n 'a,bp'`.
	StartLine int `json:"start_line"`
	EndLine   int `json:"end_line"`
}

// SedRResult is the fs_sed_r wire shape: the window plus the file's total line
// count, so the UI can paginate without a second call.
type SedRResult struct {
	Lines      []string `json:"lines"`
	TotalLines int      `json:"total_lines"`
}

// SedR reads a 1-based inclusive line window.
//
// # Semantics (pinned so the UI and the model cannot disagree)
//
//   - Lines are separated by '\n'. A trailing '\n' terminates the last line and
//     does not create an extra empty line: "a\nb\n" is 2 lines. A file without a
//     final '\n' still has its last partial line counted: "a\nb" is 2 lines.
//   - Line content excludes the separator, so a CRLF file yields lines ending in
//     '\r'. Stripping it would silently rewrite content the caller may write back;
//     filesystem.md §2 says fs_sed_r "preserves per-line \r\n/\n/EOF".
//   - The window is clamped to the file: a window past EOF is empty, not an error,
//     which is what the UI needs for a stale line number.
//   - A window wider than SedRMaxLines is refused (ErrWindowTooLarge) rather than
//     silently shortened, because a short window looks like a short file.
//
// The total line count is always produced, so the file is fully scanned. That is
// why SedR counts and slices in one pass instead of streaming a prefix.
func (o *Ops) SedR(ctx context.Context, args SedRArgs) (SedRResult, error) {
	if err := validateWindow(args.StartLine, args.EndLine); err != nil {
		return SedRResult{}, err
	}
	f, name, err := o.openRead(ctx, args.Path)
	if err != nil {
		return SedRResult{}, err
	}
	defer f.Close()
	lines, total, err := scanLines(f, args.StartLine, args.EndLine, SedRMaxLines)
	if err != nil {
		return SedRResult{}, ioError("scan", name, err)
	}
	return SedRResult{Lines: lines, TotalLines: total}, nil
}

// SedRContent scans already-read file bytes for fs_sed_r. Snapshot-backed reads use
// this after eh reconstruction instead of host openRead.
func SedRContent(content []byte, start, end int) (SedRResult, error) {
	if err := validateWindow(start, end); err != nil {
		return SedRResult{}, err
	}
	lines, total, err := scanLines(bytes.NewReader(content), start, end, SedRMaxLines)
	if err != nil {
		return SedRResult{}, err
	}
	return SedRResult{Lines: lines, TotalLines: total}, nil
}

// validateWindow enforces the wire contract's window bounds before any I/O, so a
// bad window never costs a Gate call or an open.
func validateWindow(start, end int) error {
	if start <= 0 || end <= 0 {
		return newError(CodeInvalidArg, "line numbers are 1-based and positive")
	}
	if end < start {
		// An inverted window is a client bug, distinct from an empty window past
		// EOF, which is a normal stale-line outcome.
		return newErrorf(CodeInvalidArg, "end_line %d precedes start_line %d", end, start)
	}
	if end-start+1 > SedRMaxLines {
		return newErrorf(CodeWindowTooLarge, "window of %d lines exceeds %d", end-start+1, SedRMaxLines).
			withDetail("max_lines", SedRMaxLines)
	}
	return nil
}

// scanLines counts every line in r and returns the inclusive [start,end] window plus the total.
// It holds only the window in memory plus one partial line, which is bounded by
// SedRMaxLineBytes.
//
// The scan position is carried across reads deliberately: rescanning the pending buffer from
// byte zero on every read is O(n^2) in the length of the longest line, which on an 8 MiB
// single-line file is the difference between milliseconds and minutes.
func scanLines(r io.Reader, start, end, maxWindow int) ([]string, int, error) {
	want := end - start + 1
	if want > maxWindow {
		// invariant: validateWindow has already refused this; the bound is repeated so the
		// allocation below can never be driven by an argument.
		return nil, 0, newError(CodeWindowTooLarge, "window exceeds cap")
	}
	out := make([]string, 0, want)
	sc := lineScanner{start: start, end: end, out: &out}
	pending := make([]byte, 0, ioChunkBytes)
	chunk := make([]byte, ioChunkBytes)
	for {
		n, readErr := r.Read(chunk)
		if n > 0 {
			pending = append(pending, chunk[:n]...)
			pending = sc.consume(pending)
			if len(pending) > SedRMaxLineBytes {
				return nil, sc.lineNo, newErrorf(CodeLineTooLong,
					"line %d exceeds %d bytes", sc.lineNo+1, SedRMaxLineBytes).
					withDetail("max_line_bytes", SedRMaxLineBytes)
			}
		}
		if readErr != nil {
			if errors.Is(readErr, io.EOF) {
				break
			}
			return nil, sc.lineNo, readErr
		}
	}
	// A non-empty remainder is an unterminated final line, which still counts.
	if len(pending) > 0 {
		if len(pending) > SedRMaxLineBytes {
			return nil, sc.lineNo, newErrorf(CodeLineTooLong,
				"line %d exceeds %d bytes", sc.lineNo+1, SedRMaxLineBytes).
				withDetail("max_line_bytes", SedRMaxLineBytes)
		}
		sc.lineNo++
		if sc.lineNo >= start && sc.lineNo <= end {
			out = append(out, string(pending))
		}
	}
	return out, sc.lineNo, nil
}

// lineScanner holds the mutable position of one scan so consume can resume where it stopped.
type lineScanner struct {
	lineNo int
	start  int
	end    int
	// scanFrom is the index in the pending buffer at which the next newline search begins. It
	// is what keeps a single long line linear rather than quadratic.
	scanFrom int
	out      *[]string
}

// consume emits every complete line in buf and returns the unconsumed tail, which is always the
// bytes after the last newline.
func (s *lineScanner) consume(buf []byte) []byte {
	for s.scanFrom < len(buf) {
		i := bytes.IndexByte(buf[s.scanFrom:], '\n')
		if i < 0 {
			// No newline in the remainder: remember how far we looked, so the next read does
			// not rescan these bytes.
			s.scanFrom = len(buf)
			return buf
		}
		lineEnd := s.scanFrom + i
		s.lineNo++
		if s.lineNo >= s.start && s.lineNo <= s.end {
			*s.out = append(*s.out, string(buf[:lineEnd]))
		}
		buf = buf[lineEnd+1:]
		s.scanFrom = 0
	}
	return buf
}
