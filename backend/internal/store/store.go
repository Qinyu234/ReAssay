package store

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

const (
	SchemaBlockCount = 7

	maxSchemaLineBytes = 4 << 20

	fenceMarker = "```"
)

var (
	ErrBlockCount = errors.New("store: unexpected sql block count in schema document")

	ErrEmptyBlock = errors.New("store: empty sql block")

	ErrUnbalancedSQL = errors.New("store: unbalanced sql block")

	ErrMalformedDDL = errors.New("store: malformed ddl statement")

	ErrCatalogMismatch = errors.New("store: live catalog does not match schema document")

	ErrApplyFailed = errors.New("store: schema application failed")
)

type Block struct {
	Index int

	Lang string

	SQL string
}

func Script(path string) ([]Block, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("store: open schema document: %w", err)
	}
	defer f.Close()
	return ScriptReader(f)
}

func ScriptReader(r io.Reader) ([]Block, error) {
	blocks, err := scanFences(r)
	if err != nil {
		return nil, err
	}
	if len(blocks) != SchemaBlockCount {
		return nil, fmt.Errorf("%w: found %d sql blocks, want %d", ErrBlockCount, len(blocks), SchemaBlockCount)
	}
	for i := range blocks {
		if strings.TrimSpace(blocks[i].SQL) == "" {
			return nil, fmt.Errorf("%w: block %d", ErrEmptyBlock, blocks[i].Index)
		}
	}
	return blocks, nil
}

func AllSQL(path string) (string, error) {
	blocks, err := Script(path)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	for _, b := range blocks {
		sb.WriteString(strings.TrimSpace(b.SQL))
		sb.WriteString("\n")
	}
	return sb.String(), nil
}

func scanFences(r io.Reader) ([]Block, error) {
	var (
		out     []Block
		sc      = bufio.NewScanner(r)
		inFence bool
		lang    string
		body    strings.Builder
	)
	sc.Buffer(make([]byte, 0, maxSchemaLineBytes/16), maxSchemaLineBytes)

	for sc.Scan() {
		line := sc.Text()
		trimmed := strings.TrimSpace(line)

		if !inFence {
			if info, ok := fenceOpen(trimmed); ok {
				inFence, lang = true, info
				body.Reset()
			}
			continue
		}
		if isFenceClose(trimmed) {
			if strings.EqualFold(lang, "sql") {
				out = append(out, Block{Index: len(out) + 1, Lang: "sql", SQL: body.String()})
			}
			inFence, lang = false, ""
			continue
		}
		body.WriteString(line)
		body.WriteByte('\n')
	}
	if err := sc.Err(); err != nil {
		return nil, fmt.Errorf("store: read schema document: %w", err)
	}
	return out, nil
}

func fenceOpen(line string) (lang string, ok bool) {
	if !strings.HasPrefix(line, fenceMarker) {
		return "", false
	}
	info := strings.TrimSpace(line[len(fenceMarker):])
	if info == "" {
		return "", false
	}
	return info, true
}

func isFenceClose(line string) bool {
	return strings.HasPrefix(line, fenceMarker) &&
		strings.TrimSpace(strings.TrimPrefix(line, fenceMarker)) == ""
}
