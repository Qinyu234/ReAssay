package world

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func rewriteChain(t *testing.T, chain *Chain, records []Record) {
	t.Helper()
	var buffer strings.Builder
	for _, record := range records {
		line, err := json.Marshal(record)
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		buffer.Write(line)
		buffer.WriteByte('\n')
	}
	if err := os.WriteFile(chain.Path(), []byte(buffer.String()), 0o644); err != nil {
		t.Fatalf("rewrite chain: %v", err)
	}
}

func chainRawLines(t *testing.T, chain *Chain) []string {
	t.Helper()
	raw, err := os.ReadFile(chain.Path())
	if err != nil {
		t.Fatalf("read chain: %v", err)
	}
	text := strings.TrimSuffix(string(raw), "\n")
	if text == "" {
		return nil
	}
	return strings.Split(text, "\n")
}

func writeChainRaw(t *testing.T, chain *Chain, lines []string) {
	t.Helper()
	content := ""
	if len(lines) > 0 {
		content = strings.Join(lines, "\n") + "\n"
	}
	if err := os.WriteFile(chain.Path(), []byte(content), 0o644); err != nil {
		t.Fatalf("write chain: %v", err)
	}
}

func jsonKeys(t *testing.T, raw []byte) map[string]bool {
	t.Helper()
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	out := make(map[string]bool, len(fields))
	for key := range fields {
		out[key] = true
	}
	return out
}
