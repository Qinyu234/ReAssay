package fsops

import (
	"bytes"
	"context"
	"errors"
	"io"
)

type SedRArgs struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id,omitempty"`

	StartLine int `json:"start_line"`
	EndLine   int `json:"end_line"`
}

type SedRResult struct {
	Lines      []string `json:"lines"`
	TotalLines int      `json:"total_lines"`
}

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

func validateWindow(start, end int) error {
	if start <= 0 || end <= 0 {
		return newError(CodeInvalidArg, "line numbers are 1-based and positive")
	}
	if end < start {

		return newErrorf(CodeInvalidArg, "end_line %d precedes start_line %d", end, start)
	}
	if end-start+1 > SedRMaxLines {
		return newErrorf(CodeWindowTooLarge, "window of %d lines exceeds %d", end-start+1, SedRMaxLines).
			withDetail("max_lines", SedRMaxLines)
	}
	return nil
}

func scanLines(r io.Reader, start, end, maxWindow int) ([]string, int, error) {
	want := end - start + 1
	if want > maxWindow {
		return nil, 0, newError(CodeWindowTooLarge, "window exceeds cap")
	}
	if want < 0 {
		want = 0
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

type lineScanner struct {
	lineNo int
	start  int
	end    int

	scanFrom int
	out      *[]string
}

func (s *lineScanner) consume(buf []byte) []byte {
	for s.scanFrom < len(buf) {
		i := bytes.IndexByte(buf[s.scanFrom:], '\n')
		if i < 0 {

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
