package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func chainJournal(t *testing.T) (*Journal, string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), JournalFile)
	j, err := OpenJournal(path)
	if err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 3; i++ {
		if err := j.Append(Grant{
			V: FormatVersion, Kind: KindGrant,
			GrantID: "g" + string(rune('0'+i)), Capability: CapabilityRead,
			IssuedBy: "human:test", IssuedAt: int64(1000 + i),
		}); err != nil {
			t.Fatalf("append %d: %v", i, err)
		}
	}
	return j, path
}

func chainLines(t *testing.T, path string) []string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	trimmed := strings.TrimSpace(string(raw))
	if trimmed == "" {
		return nil
	}
	return strings.Split(trimmed, "\n")
}

func TestJournalSeqIsContiguousAndChained(t *testing.T) {
	_, path := chainJournal(t)
	lines := chainLines(t, path)
	if len(lines) != 3 {
		t.Fatalf("want 3 lines, got %d", len(lines))
	}
	if got := lineHash([]byte(lines[0])); got == "" {
		t.Fatal("hash must not be empty")
	}

	reopened, err := OpenJournal(path)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	grants := reopened.Grants()
	if len(grants) != 3 {
		t.Fatalf("want 3 grants, got %d", len(grants))
	}
	for i, grant := range grants {
		if grant.Seq != uint64(i+1) {
			t.Fatalf("grant %d has seq %d", i, grant.Seq)
		}
		wantPrev := ""
		if i > 0 {
			wantPrev = lineHash([]byte(lines[i-1]))
		}
		if grant.Prev != wantPrev {
			t.Fatalf("grant %d prev %q, want %q", i, grant.Prev, wantPrev)
		}
	}

	if err := reopened.Append(Grant{V: FormatVersion, Kind: KindGrant, GrantID: "g4"}); err != nil {
		t.Fatalf("append after reopen: %v", err)
	}
	if got := chainLines(t, path); len(got) != 4 {
		t.Fatalf("want 4 lines after reopen append, got %d", len(got))
	}
}

func TestJournalRejectsTamperedLine(t *testing.T) {
	_, path := chainJournal(t)
	lines := chainLines(t, path)
	lines[1] = strings.Replace(lines[1], `"issued_at":1002`, `"issued_at":9999`, 1)
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenJournal(path); err == nil {
		t.Fatal("a rewritten line must break the chain")
	}
}

func TestJournalRejectsSeqGap(t *testing.T) {
	_, path := chainJournal(t)
	lines := chainLines(t, path)
	var record map[string]any
	if err := json.Unmarshal([]byte(lines[1]), &record); err != nil {
		t.Fatal(err)
	}
	record["seq"] = 9
	rewritten, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	lines[1] = string(rewritten)
	if err := os.WriteFile(path, []byte(strings.Join(lines, "\n")+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := OpenJournal(path); err == nil {
		t.Fatal("a seq gap must be refused")
	}
}
