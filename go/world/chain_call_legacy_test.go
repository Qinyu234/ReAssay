package world

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestEmptyCallKeepsLegacyBytes(t *testing.T) {
	record := Record{
		Seq:   1,
		At:    time.Date(2026, 11, 21, 4, 0, 0, 0, time.UTC),
		Cmd:   "echo hi",
		Group: "g1",
		Stage: 1,
		Hash:  strings.Repeat("a", 64),
	}
	line, err := json.Marshal(record)
	if err != nil {
		t.Fatal(err)
	}
	want := `{"seq":1,"at":"2026-11-21T04:00:00Z","cmd":"echo hi","pairs":null,"group":"g1","stage":1,"hash":"` +
		strings.Repeat("a", 64) + `"}`
	if string(line) != want {
		t.Fatalf("record bytes with empty call changed:\n got %s\nwant %s", line, want)
	}
	if bytes.Contains(line, []byte(`"call"`)) {
		t.Fatalf("record with empty call should not contain the call key: %s", line)
	}

	input, err := json.Marshal(recordDigestInput{
		Seq: record.Seq, At: record.At, Cmd: record.Cmd, Pairs: record.Pairs,
		Group: record.Group, Stage: record.Stage,
	})
	if err != nil {
		t.Fatal(err)
	}
	wantInput := `{"seq":1,"at":"2026-11-21T04:00:00Z","cmd":"echo hi","pairs":null,"group":"g1","stage":1}`
	if string(input) != wantInput {
		t.Fatalf("digest input for empty call changed:\n got %s\nwant %s", input, wantInput)
	}

	w := tempWorld(t)
	chain, err := OpenChain(w.State())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := chain.Append("echo hi > a.txt", nil); err != nil {
		t.Fatalf("append: %v", err)
	}
	appended := chainRawLines(t, chain)
	if len(appended) != 1 {
		t.Fatalf("chain line count = %d, want 1", len(appended))
	}
	if bytes.Contains([]byte(appended[0]), []byte(`"call"`)) {
		t.Fatalf("Append wrote a legacy-format record containing the call key: %s", appended[0])
	}
}
