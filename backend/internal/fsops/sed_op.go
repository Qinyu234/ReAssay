package fsops

import (
	"bytes"
	"context"
	"io"
	"os"
)

type SedArgs struct {
	Path       string `json:"path"`
	BaseSnapID string `json:"base_snap_id,omitempty"`

	Program string `json:"program"`
}

type SedResult struct {
	Path      string       `json:"path"`
	NewDigest string       `json:"new_digest"`
	Changed   bool         `json:"changed"`
	Lines     int          `json:"lines"`
	Comp      Compensation `json:"-"`
}

func (o *Ops) Sed(ctx context.Context, args SedArgs) (SedResult, error) {
	prog, err := ParseSedProgram(args.Program)
	if err != nil {
		return SedResult{}, err
	}
	f, name, err := o.openRead(ctx, args.Path)
	if err != nil {
		return SedResult{}, err
	}
	orig, tooBig, err := readWhole(f)
	f.Close()
	if err != nil {
		return SedResult{}, ioError("read", name, err)
	}
	if tooBig {
		return SedResult{}, newErrorf(CodeOutputTooLarge,
			"fs_sed refuses files over %d bytes", SedMaxFileBytes).
			withDetail("max_bytes", SedMaxFileBytes)
	}

	out, changed, lines := applySedBytes(orig, prog)
	if !changed {
		return SedResult{Path: name, Lines: lines, Comp: Compensation{Op: "fs_sed"}}, nil
	}
	if len(out) > SedMaxFileBytes {
		return SedResult{}, newErrorf(CodeOutputTooLarge,
			"fs_sed output would exceed %d bytes", SedMaxFileBytes).
			withDetail("max_bytes", SedMaxFileBytes)
	}
	return o.writeSedResult(ctx, name, orig, out, lines)
}

func (o *Ops) writeSedResult(ctx context.Context, name string, pre, post []byte, lines int) (SedResult, error) {
	preDigest, err := o.putPreImage(pre)
	if err != nil {
		return SedResult{}, err
	}
	postDigest, err := o.putPreImage(post)
	if err != nil {
		return SedResult{}, err
	}
	if err := o.gateCheck(ctx, ActionWrite, name); err != nil {
		return SedResult{}, err
	}
	if err := o.writeFileAtomic(ctx, name, post, DefaultFileMode); err != nil {
		return SedResult{}, err
	}
	return SedResult{
		Path:      name,
		NewDigest: postDigest,
		Changed:   true,
		Lines:     lines,
		Comp: Compensation{
			Op:    "fs_sed",
			Steps: []Step{{Kind: StepRebindPath, Path: name, Digest: preDigest}},
		},
	}, nil
}

func readWhole(f *os.File) (data []byte, tooBig bool, err error) {
	data, err = io.ReadAll(io.LimitReader(f, SedMaxFileBytes+1))
	if err != nil {
		return nil, false, err
	}
	if int64(len(data)) > SedMaxFileBytes {
		return nil, true, nil
	}
	return data, false, nil
}

func (o *Ops) putPreImage(data []byte) (string, error) {
	if o.blobs == nil {
		return "", newError(CodeInternal, "mutating operator requires a BlobStore")
	}
	digest, err := o.blobs.Put(data)
	if err != nil {
		return "", wrapErrorf(CodeIOFailure, err, "cas put")
	}
	if digest == "" {
		return "", newError(CodeInternal, "cas returned an empty digest")
	}
	return digest, nil
}

func applySedBytes(src []byte, p SedProgram) ([]byte, bool, int) {
	var out bytes.Buffer
	out.Grow(len(src))
	changed := false
	lineNo := 0
	for len(src) > 0 {
		lineNo++
		var line []byte
		if i := bytes.IndexByte(src, '\n'); i >= 0 {
			line, src = src[:i+1], src[i+1:]
		} else {
			line, src = src, nil
		}
		if !p.inRange(lineNo) {
			out.Write(line)
			continue
		}
		body, term := splitTerminator(line)
		newBody := p.substitute(body)
		if !bytes.Equal(newBody, body) {
			changed = true
		}
		out.Write(newBody)
		out.Write(term)
	}
	if lineNo == 0 {

		return nil, false, 0
	}
	return out.Bytes(), changed, lineNo
}

func (p SedProgram) inRange(n int) bool {
	if !p.HasRange {
		return true
	}
	return n >= p.StartLine && n <= p.EndLine
}

func splitTerminator(line []byte) (body, term []byte) {
	n := len(line)
	if n == 0 || line[n-1] != '\n' {
		return line, nil
	}
	if n > 1 && line[n-2] == '\r' {
		return line[:n-2], line[n-2:]
	}
	return line[:n-1], line[n-1:]
}

func (p SedProgram) substitute(body []byte) []byte {
	find := []byte(p.Find)
	if len(find) == 0 {

		panic("fsops: SedProgram with empty Find reached substitute")
	}
	if !p.Global {
		return replaceFirst(body, find, []byte(p.Replace))
	}
	return bytes.ReplaceAll(body, find, []byte(p.Replace))
}

func replaceFirst(body, find, repl []byte) []byte {
	i := bytes.Index(body, find)
	if i < 0 {
		return body
	}
	out := make([]byte, 0, len(body)-len(find)+len(repl))
	out = append(out, body[:i]...)
	out = append(out, repl...)
	return append(out, body[i+len(find):]...)
}
