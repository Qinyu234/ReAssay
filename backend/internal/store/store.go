// Package store owns the physical-schema bootstrap for ReAssay's single-writer
// SQLite database: extraction of the DDL from docs/schema_and_contracts.md,
// statement splitting, schema introspection, and the minimal driver-neutral
// Engine interface the rest of the backend codes against.
//
// # Why an Engine interface instead of database/sql directly
//
// The pinned driver is modernc.org/sqlite, a third-party module whose adoption
// is deliberately deferred (see README.md). This package therefore defines the
// exact four-method surface the backend needs and lets the integration step
// bind it to a real driver:
//
//	Exec / Query / QueryRow / BeginTx
//
// BeginTx is required to emit BEGIN IMMEDIATE. Every write path in ReAssay
// depends on acquiring the write lock up front (concurrency.md §3 phase 2): a
// deferred BEGIN surfaces contention as SQLITE_BUSY at the first statement
// instead of at the transaction boundary, which breaks the
// read-probe-then-commit protocol. Implementations MUST emit BEGIN IMMEDIATE.
//
// # Schema is law
//
// All DDL lives in docs/schema_and_contracts.md (26 tables, 19 triggers,
// 10 indexes). This package never restates it: Script reads the document at
// bootstrap time, so a schema edit that is not accompanied by a code change
// fails the catalog assertions instead of drifting silently.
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
	// SchemaBlockCount is the number of ```sql fenced blocks in
	// docs/schema_and_contracts.md. It is asserted, never assumed: a document
	// that gains or loses a fence fails loudly instead of half-applying.
	SchemaBlockCount = 7

	// maxSchemaLineBytes bounds one document line. Schema lines are long
	// (CREATE TABLE with trailing comments), so the scanner default of 64 KiB
	// is too tight.
	maxSchemaLineBytes = 4 << 20

	// fenceMarker opens and closes a fenced markdown block.
	fenceMarker = "```"
)

// Sentinel errors. Callers match with errors.Is; the messages stay readable.
var (
	// ErrBlockCount reports a schema document whose ```sql block count is not
	// SchemaBlockCount.
	ErrBlockCount = errors.New("store: unexpected sql block count in schema document")
	// ErrEmptyBlock reports a fenced block with no executable text.
	ErrEmptyBlock = errors.New("store: empty sql block")
	// ErrUnbalancedSQL reports a trigger body whose BEGIN/END never closes.
	ErrUnbalancedSQL = errors.New("store: unbalanced sql block")
	// ErrMalformedDDL reports a CREATE statement without a parseable name.
	ErrMalformedDDL = errors.New("store: malformed ddl statement")
	// ErrCatalogMismatch reports a live database whose tables/triggers/indexes
	// differ from the schema document.
	ErrCatalogMismatch = errors.New("store: live catalog does not match schema document")
	// ErrApplyFailed wraps a statement failure during schema bootstrap.
	ErrApplyFailed = errors.New("store: schema application failed")
)

// Block is one ```sql fenced block from the schema document.
type Block struct {
	// Index is 1-based document order.
	Index int
	// Lang is the fence info string; accepted blocks always carry "sql".
	Lang string
	// SQL is the block body, verbatim, without the fence lines.
	SQL string
}

// Script reads the schema document at path and returns its ```sql blocks in
// document order.
//
// The path is explicit rather than an embed so tests can assert against the
// real document while an installed binary can point at a shipped copy. A
// missing file surfaces as a wrapped os.ErrNotExist.
func Script(path string) ([]Block, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("store: open schema document: %w", err)
	}
	defer f.Close()
	return ScriptReader(f)
}

// ScriptReader is Script over an arbitrary reader.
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

// AllSQL concatenates every block in document order into one script.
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

// scanFences walks the markdown line by line, collecting fenced blocks whose
// info string is "sql".
//
// A fence never closed (a truncated document) is ignored rather than
// half-collected, which makes the count assertion the failure mode rather than
// a plausible-looking partial schema.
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

// fenceOpen recognises an opening fence and returns its info string.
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

// isFenceClose reports whether line is a bare closing fence.
func isFenceClose(line string) bool {
	return strings.HasPrefix(line, fenceMarker) &&
		strings.TrimSpace(strings.TrimPrefix(line, fenceMarker)) == ""
}
