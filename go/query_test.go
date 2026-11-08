package main

import (
	"net/http"
	"strings"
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
	if frame, _ := body["frame"].(string); frame == "" {
		t.Fatalf("at/0 must name the frame a backtest can start from, got %v", body)
	}
	if after := len(server.Journal.Snapshots()); after != before {
		t.Fatalf("an HTTP query must not append history: %d -> %d", before, after)
	}
}

// TestExternalsListTheirIdentity: an external entity is registered with a
// formal identity, and the list is a view, not a network call.
func TestExternalsListTheirIdentity(t *testing.T) {
	ts, _ := testHTTPServer(t)
	status, body := getJSON(t, ts.URL+"/v1/externals")
	if status != http.StatusOK {
		t.Fatalf("externals must be 200, got %d / %v", status, body)
	}
	rows, ok := body["externals"].([]any)
	if !ok || len(rows) == 0 {
		t.Fatalf("externals must be a non-empty list, got %v", body["externals"])
	}
	first, _ := rows[0].(map[string]any)
	if first["impl"] != "exec" || first["auth_ref"] != "local:exec" {
		t.Fatalf("exec must carry its formal identity, got %v", first)
	}
}

// TestEveryExternalCapabilityDeclaresIdentity: the registration rule is total.
func TestEveryExternalCapabilityDeclaresIdentity(t *testing.T) {
	for impl, c := range capabilityTable {
		if c.Class == ClassExternal && strings.TrimSpace(c.AuthRef) == "" {
			t.Errorf("external capability %q has no identity", impl)
		}
		if c.Class == ClassInternal && c.AuthRef != "" {
			t.Errorf("internal capability %q carries an external identity", impl)
		}
	}
}

// TestExternalIdentityIsRecordedWithTheCall: the identity is part of history,
// not just a field on the registration table.
func TestExternalIdentityIsRecordedWithTheCall(t *testing.T) {
	server, _ := openTreeServer(t, map[string]string{"a.md": "x\n"})
	grantManifest(t, server, "exec@v1")
	runText(t, server, `exec "echo hi"`)
	for _, c := range server.Journal.Calls() {
		if c.Capability == "exec" {
			if c.AuthRef != "local:exec" {
				t.Fatalf("exec call must record its identity, got %+v", c)
			}
			return
		}
	}
	t.Fatal("exec call was not recorded")
}
