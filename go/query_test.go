package main

import (
	"net/http"
	"testing"
)

// TestFilesAtIsAReadOnlyProjection: timetravel is a query, not an instruction.
// Asking for a past world must not append to the journal that defines it.
func TestFilesAtIsAReadOnlyProjection(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{"a.md": "one\n"})
	grantManifest(t, server, "write@v1")
	if out := runText(t, server, `write a.md "two\n"`); out.Effect != EffectOK {
		t.Fatalf("write must succeed, got %+v", out)
	}
	before := len(server.Journal.Snapshots())
	files, _, err := server.FilesAt(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 {
		t.Fatalf("frame 0 must have one file, got %v", files)
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("a query must not append history: %d -> %d", before, after)
	}
}

// TestAtHTTPIsAProjection: the HTTP face of the same query.
func TestAtHTTPIsAProjection(t *testing.T) {
	ts, server := testHTTPServer(t)
	before := len(server.Journal.Snapshots())
	status, body := getJSON(t, ts.URL+"/v1/at/0")
	if status != http.StatusOK {
		t.Fatalf("at/0 must be 200, got %d / %v", status, body)
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("an HTTP query must not append history: %d -> %d", before, after)
	}
}
