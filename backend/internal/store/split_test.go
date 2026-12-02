package store

import (
	"errors"
	"strings"
	"testing"
)

func TestSplitStatementsHandlesTriggerBodies(t *testing.T) {
	blocks, err := Script(schemaDocPath)
	if err != nil {
		t.Fatalf("Script: %v", err)
	}

	wantPerBlock := []int{4, 5, 11, 4, 5, 3, 27}
	total := 0
	for i, b := range blocks {
		stmts, err := SplitStatements(b.SQL)
		if err != nil {
			t.Fatalf("block %d: SplitStatements: %v", i, err)
		}
		if got := len(stmts); got != wantPerBlock[i] {
			t.Errorf("block %d statement count = %d, want %d\n---\n%s", i, got, wantPerBlock[i], strings.Join(stmts, "\n;;\n"))
		}
		total += len(stmts)
		for _, s := range stmts {
			if strings.TrimSpace(s) == "" {
				t.Errorf("block %d produced an empty statement", i)
			}

			if hasWord(s, "BEGIN") != hasWord(s, "END") {
				t.Errorf("block %d statement has mismatched BEGIN/END:\n%s", i, s)
			}
		}
	}
	if want := 59; total != want {
		t.Fatalf("total statements = %d, want %d", total, want)
	}
}

func hasWord(s, w string) bool {
	upper, target := strings.ToUpper(s), strings.ToUpper(w)
	for i := 0; i+len(target) <= len(upper); i++ {
		if upper[i:i+len(target)] != target {
			continue
		}
		beforeOK := i == 0 || !splitIsWordByte(upper[i-1])
		after := i + len(target)
		afterOK := after == len(upper) || !splitIsWordByte(upper[after])
		if beforeOK && afterOK {
			return true
		}
	}
	return false
}

func splitIsWordByte(c byte) bool {
	return c == '_' || (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || (c >= '0' && c <= '9')
}

func TestSplitStatementsKeepsWholeTriggerAsOneStatement(t *testing.T) {
	src := `CREATE TRIGGER a BEFORE UPDATE ON t
BEGIN SELECT RAISE(ABORT, 'a;b'); END;
CREATE TRIGGER b BEFORE DELETE ON t
BEGIN SELECT RAISE(ABORT, 'c'); END;`
	stmts, err := SplitStatements(src)
	if err != nil {
		t.Fatalf("SplitStatements: %v", err)
	}
	if len(stmts) != 2 {
		t.Fatalf("got %d statements, want 2: %q", len(stmts), stmts)
	}
	if !strings.Contains(stmts[0], "BEGIN SELECT RAISE") || !strings.HasSuffix(stmts[0], "END") {
		t.Errorf("first statement not a whole trigger: %q", stmts[0])
	}

	if !strings.Contains(stmts[0], "'a;b'") {
		t.Errorf("string literal was corrupted: %q", stmts[0])
	}
}

func TestSplitStatementsIgnoresCommentsAndQuotedSemicolons(t *testing.T) {
	src := "-- a comment; with a semicolon\n" +
		"CREATE TABLE t (a TEXT DEFAULT 'x;y'); /* block; comment */\n" +
		"CREATE TABLE u (b TEXT);\n"
	stmts, err := SplitStatements(src)
	if err != nil {
		t.Fatalf("SplitStatements: %v", err)
	}
	if len(stmts) != 2 {
		t.Fatalf("got %d statements, want 2: %q", len(stmts), stmts)
	}
	if !strings.Contains(stmts[0], "'x;y'") {
		t.Errorf("quoted semicolon split the statement: %q", stmts[0])
	}
}

func TestSplitStatementsRejectsUnbalancedTrigger(t *testing.T) {
	if _, err := SplitStatements("CREATE TRIGGER a BEFORE UPDATE ON t BEGIN SELECT RAISE(ABORT, 'x'); END"); err != nil {
		t.Fatalf("a trailing END without ';' should still close cleanly: %v", err)
	}
	if _, err := SplitStatements("CREATE TRIGGER a BEGIN SELECT 1;"); !errors.Is(err, ErrUnbalancedSQL) {
		t.Fatalf("err = %v, want ErrUnbalancedSQL", err)
	}
}

func TestSplitStatementsEmptyInput(t *testing.T) {
	stmts, err := SplitStatements("  \n\t -- only a comment\n")
	if err != nil {
		t.Fatalf("SplitStatements: %v", err)
	}
	if len(stmts) != 0 {
		t.Fatalf("got %d statements, want 0: %q", len(stmts), stmts)
	}
}
