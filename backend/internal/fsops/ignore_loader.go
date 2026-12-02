package fsops

import (
	"bytes"
	"context"
	"strings"
)

func (o *Ops) IgnoreLines(dir string) ([]string, error) {
	name := joinName(dir, ignoreFileName)
	cleaned, err := o.clean("ignore", name)
	if err != nil {
		return nil, err
	}
	if err := o.gateCheck(context.Background(), ActionRead, cleaned); err != nil {

		return nil, nil
	}
	data, err := o.root.ReadFile(cleaned)
	if err != nil {
		return nil, nil
	}
	return splitIgnoreLines(data), nil
}

const ignoreFileName = ".gitignore"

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

var utf8BOM = []byte{0xEF, 0xBB, 0xBF}
