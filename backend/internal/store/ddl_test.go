package store

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// schemaDocPath is the single source of truth for DDL. Tests read the real
// document, never a copy, so a schema edit that is not accompanied by a code
// change fails here rather than in production.
const schemaDocPath = "../../../docs/schema_and_contracts.md"

func TestScriptExtractsExactlySevenBlocksFromTheRealSchemaDoc(t *testing.T) {
	blocks, err := Script(schemaDocPath)
	if err != nil {
		t.Fatalf("Script(%q): %v", schemaDocPath, err)
	}
	if got, want := len(blocks), SchemaBlockCount; got != want {
		t.Fatalf("block count = %d, want %d", got, want)
	}

	// Indexes are 1-based and must survive document edits in order.
	wantFirstStatement := []string{
		"PRAGMA foreign_keys = ON;",        // 0 preamble / pragmas
		"CREATE TABLE meta_workspaces",     // 1.1 admin plane
		"CREATE TABLE file_blobs",          // 1.2 CAS + history
		"CREATE TABLE context_streams",     // 1.3 context projection
		"CREATE TABLE session_grants",      // 1.4 run state
		"CREATE TABLE trace_span_starts",   // 1.5 OTel ES
		"CREATE TRIGGER trg_no_upd_tx_log", // 1.6 triggers + indexes
	}
	for i, want := range wantFirstStatement {
		if got := blocks[i].Index; got != i+1 {
			t.Errorf("blocks[%d].Index = %d, want %d", i, got, i+1)
		}
		if got := blocks[i].Lang; got != "sql" {
			t.Errorf("blocks[%d].Lang = %q, want %q", i, got, "sql")
		}
		if !strings.Contains(blocks[i].SQL, want) {
			t.Errorf("blocks[%d] does not contain %q", i, want)
		}
	}
}

func TestScriptBlocksAreOrderedAndDisjoint(t *testing.T) {
	blocks, err := Script(schemaDocPath)
	if err != nil {
		t.Fatalf("Script: %v", err)
	}
	seen := make(map[string]int, len(blocks))
	for _, b := range blocks {
		if _, dup := seen[b.SQL]; dup {
			t.Fatalf("block %d duplicates block %d", b.Index, seen[b.SQL])
		}
		seen[b.SQL] = b.Index
	}

	// Concatenation must preserve the document order, which is what makes the
	// DDL executable as one script.
	joined, err := AllSQL(schemaDocPath)
	if err != nil {
		t.Fatalf("AllSQL: %v", err)
	}
	last := -1
	for _, b := range blocks {
		at := strings.Index(joined, strings.TrimSpace(b.SQL))
		if at < 0 {
			t.Fatalf("block %d missing from AllSQL output", b.Index)
		}
		if at <= last {
			t.Fatalf("block %d is out of document order", b.Index)
		}
		last = at
	}
}

func TestScriptRejectsWrongBlockCount(t *testing.T) {
	md := "intro\n\n```sql\nCREATE TABLE only_one (a TEXT);\n```\n\ntrailing\n"
	_, err := ScriptReader(strings.NewReader(md))
	if !errors.Is(err, ErrBlockCount) {
		t.Fatalf("ScriptReader err = %v, want ErrBlockCount", err)
	}
	if !strings.Contains(err.Error(), "1") || !strings.Contains(err.Error(), "7") {
		t.Fatalf("error %q should name both the observed and expected counts", err)
	}
}

func TestScriptRejectsEmptyBlock(t *testing.T) {
	var sb strings.Builder
	for i := 0; i < SchemaBlockCount; i++ {
		if i == 3 {
			sb.WriteString("```sql\n\n```\n")
			continue
		}
		sb.WriteString("```sql\nCREATE TABLE t")
		sb.WriteString(string(rune('a' + i)))
		sb.WriteString(" (x TEXT);\n```\n")
	}
	_, err := ScriptReader(strings.NewReader(sb.String()))
	if !errors.Is(err, ErrEmptyBlock) {
		t.Fatalf("err = %v, want ErrEmptyBlock", err)
	}
}

func TestScriptIgnoresNonSQLFencesAndUnclosedTail(t *testing.T) {
	var sb strings.Builder
	sb.WriteString("```go\nfunc main() {}\n```\n")
	for i := 0; i < SchemaBlockCount; i++ {
		sb.WriteString("```sql\nCREATE TABLE t")
		sb.WriteString(string(rune('a' + i)))
		sb.WriteString(" (x TEXT);\n```\n")
	}
	sb.WriteString("```sql\nnever closed\n")
	blocks, err := ScriptReader(strings.NewReader(sb.String()))
	if err != nil {
		t.Fatalf("ScriptReader: %v", err)
	}
	if len(blocks) != SchemaBlockCount {
		t.Fatalf("block count = %d, want %d", len(blocks), SchemaBlockCount)
	}
	if strings.Contains(blocks[0].SQL, "func main") {
		t.Fatal("non-sql fence leaked into sql blocks")
	}
}

func TestScriptMissingFileIsAnError(t *testing.T) {
	_, err := Script(filepath.Join(t.TempDir(), "nope.md"))
	if err == nil {
		t.Fatal("want error for missing schema document")
	}
	if !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("err = %v, want wrapped os.ErrNotExist", err)
	}
}
