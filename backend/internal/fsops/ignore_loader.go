package fsops

import (
	"bytes"
	"context"
	"strings"
)

// IgnoreLines implements IgnoreLoader against this mount: it reads
// dir/.gitignore through the Gate, which makes an ignore file a ContentRead like
// any other.
//
// A private workspace's ignore file therefore taints the session exactly as
// reading any other file would. That is deliberate: the ignore file's contents
// decide which paths the caller learns about, so it is an information source, not
// configuration.
//
// The path is passed through guard.Clean like any other: "./.gitignore" at the
// mount root is a legitimate name, and securepath's deny list for ".git" is a
// prefix check on the directory name, not on a file called ".gitignore".
func (o *Ops) IgnoreLines(dir string) ([]string, error) {
	name := joinName(dir, ignoreFileName)
	cleaned, err := o.clean("ignore", name)
	if err != nil {
		return nil, err
	}
	if err := o.gateCheck(context.Background(), ActionRead, cleaned); err != nil {
		// A missing or refused ignore file must not fail the walk: the walk's
		// answer would then depend on a refusal. A refusal is treated exactly like
		// absence because the matcher's contract is "these patterns apply", and an
		// unreadable file contributes none. The skip is visible in the caller's
		// result as an ignored-pattern difference only, never as an error.
		return nil, nil
	}
	data, err := o.root.ReadFile(cleaned)
	if err != nil {
		return nil, nil
	}
	return splitIgnoreLines(data), nil
}

// ignoreFileName is the only ignore file this layer reads.
const ignoreFileName = ".gitignore"

// splitIgnoreLines splits an ignore file into lines, dropping a UTF-8 BOM and the
// trailing empty element. The '\r' trim is explicit because a CRLF ignore file is
// common on Windows and a stray '\r' would make every pattern miss.
func splitIgnoreLines(data []byte) []string {
	data = bytes.TrimPrefix(data, utf8BOM)
	if len(data) == 0 {
		return nil
	}
	raw := strings.Split(string(data), "\n")
	out := make([]string, 0, len(raw))
	for _, ln := range raw {
		out = append(out, strings.TrimSuffix(ln, "\r"))
	}
	if n := len(out); n > 0 && out[n-1] == "" {
		out = out[:n-1]
	}
	return out
}

// utf8BOM is the byte-order mark a Windows editor may prepend.
var utf8BOM = []byte{0xEF, 0xBB, 0xBF}
