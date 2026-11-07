package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// A delete leaves a tombstone: the name is gone from the world, but the content
// is still recoverable. Reusing that name must not happen by default — the
// caller has to be told something used to be there, and say explicitly whether
// it wants it back or wants to replace it.

// tombstonedServer imports one file, deletes it, and leaves the state ready for
// a name-reuse attempt.
func tombstonedServer(t *testing.T) (*Server, string) {
	t.Helper()
	root := t.TempDir()
	worldDir := filepath.Join(root, "world")
	if err := os.MkdirAll(worldDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worldDir, "a.md"), []byte("original\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(worldDir, "b.md"), []byte("other\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	server, err := OpenServer(filepath.Join(root, "state"), worldDir, func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)

	// A mounted deployment issues no grants; the grants here are explicit.
	for _, grant := range []struct{ capability, manifest string }{
		{CapabilityWrite, "write@v1"},
		{"delete_path", "delete_path@v1"},
		{"restore_path", "restore_path@v1"},
		{"move_path", "move_path@v1"},
		{"copy_path", "copy_path@v1"},
		{"append", "append@v1"},
		{"write_blob", "write_blob@v1"},
	} {
		if err := server.Journal.Append(Grant{
			V: FormatVersion, Kind: KindGrant,
			GrantID:    "g-" + grant.manifest,
			User:       "local",
			Capability: grant.capability,
			Version:    grant.manifest,
			Paths:      []string{"**"},
			IssuedBy:   "human:test",
			IssuedAt:   0,
		}); err != nil {
			t.Fatal(err)
		}
	}

	// Delete a.md, leaving a tombstone.
	out, err := server.invoke(Invocation{
		User: "local", Capability: "delete_path", Manifest: "delete_path@v1",
		Paths: []string{"a.md"}, Origin: "edit",
	}, "", []string{"a.md"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Permitted() {
		t.Fatalf("the delete must run, got %+v", out)
	}
	if _, present := server.Journal.Projected()["a.md"]; present {
		t.Fatal("a.md must be gone from the world after delete")
	}
	if blob, ok := server.Journal.Tombstones()["a.md"]; !ok || blob == "" {
		t.Fatalf("the tombstone must keep the content address, got %q / %v", blob, ok)
	}
	return server, "a.md"
}

// TestReusingADeletedNameIsRefused is the point of the tombstone: the caller is
// told what used to be there instead of silently losing it.
func TestReusingADeletedNameIsRefused(t *testing.T) {
	server, path := tombstonedServer(t)

	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		Paths: []string{path},
	}, "", []string{path, "new content\n"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Permitted() {
		t.Fatal("writing over a deleted name must be refused by default")
	}
	if !strings.Contains(out.Detail, CodeTombstoned) {
		t.Fatalf("the refusal must name the tombstone, got %q", out.Detail)
	}
	// The message has to say the content is recoverable and how.
	if !strings.Contains(out.Detail, "restore_path") || !strings.Contains(out.Detail, "over_tombstone") {
		t.Fatalf("the refusal must offer both ways forward, got %q", out.Detail)
	}
	if _, present := server.Journal.Projected()[path]; present {
		t.Fatal("a refused write must not create the file")
	}
}

// TestOverTombstoneReplacesDeliberately is the explicit path: with the flag the
// caller has said it knows, and the write goes through.
func TestOverTombstoneReplacesDeliberately(t *testing.T) {
	server, path := tombstonedServer(t)

	out, err := server.invoke(Invocation{
		User: "local", Capability: CapabilityWrite, Manifest: "write@v1",
		Paths: []string{path},
	}, "", []string{path, "new content\n"}, map[string]string{CodeOverTombstoneArg: "true"})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Permitted() {
		t.Fatalf("an explicit replacement must be allowed, got %+v", out)
	}
	projected := server.Journal.Projected()
	if projected[path] == "" {
		t.Fatal("the replacement must put the file back")
	}
	body, err := server.Store.Get(projected[path])
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "new content\n" {
		t.Fatalf("the replacement must hold the new bytes, got %q", body)
	}
	// Replacing deliberately clears the tombstone: the name now holds new content.
	if _, still := server.Journal.Tombstones()[path]; still {
		t.Fatal("an explicit replacement must clear the tombstone")
	}
}

// TestRestorePathLiftsTheTombstone is the recovery path: the original bytes come
// back, and no overwrite was needed.
func TestRestorePathLiftsTheTombstone(t *testing.T) {
	server, path := tombstonedServer(t)

	out, err := server.invoke(Invocation{
		User: "local", Capability: "restore_path", Manifest: "restore_path@v1",
		Paths: []string{path}, Origin: "edit",
	}, "", []string{path}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if !out.Permitted() {
		t.Fatalf("restore must run, got %+v", out)
	}
	projected := server.Journal.Projected()
	body, err := server.Store.Get(projected[path])
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "original\n" {
		t.Fatalf("restore must bring the original bytes back, got %q", body)
	}
	if _, still := server.Journal.Tombstones()[path]; still {
		t.Fatal("restore must clear the tombstone")
	}
}

// TestRestoringAPresentPathIsRefused keeps the pair honest: there is nothing to
// lift when the name is in use.
func TestRestoringAPresentPathIsRefused(t *testing.T) {
	server, _ := tombstonedServer(t)

	out, err := server.invoke(Invocation{
		User: "local", Capability: "restore_path", Manifest: "restore_path@v1",
		Paths: []string{"b.md"},
	}, "", []string{"b.md"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if out.Permitted() {
		t.Fatal("restoring a present path must be refused")
	}
}

// TestMoveAndCopyIntoADeletedNameAreRefused covers the other two ways a name can
// be taken over.
func TestMoveAndCopyIntoADeletedNameAreRefused(t *testing.T) {
	server, path := tombstonedServer(t)

	for _, tc := range []struct{ manifest, capability string }{
		{"move_path@v1", "move_path"},
		{"copy_path@v1", "copy_path"},
	} {
		out, err := server.invoke(Invocation{
			User: "local", Capability: tc.capability, Manifest: tc.manifest,
			Paths: []string{"b.md", path},
		}, "", []string{"b.md", path}, nil)
		if err != nil {
			t.Fatal(err)
		}
		if out.Permitted() {
			t.Fatalf("%s into a deleted name must be refused", tc.manifest)
		}
		if !strings.Contains(out.Detail, CodeTombstoned) {
			t.Fatalf("%s refusal must name the tombstone, got %q", tc.manifest, out.Detail)
		}
	}
}

// TestTombstoneIsDerivedNotStored pins the derivation rule: the tombstone is a
// fold over frames, so a restart rebuilds it without a side table.
func TestTombstoneIsDerivedNotStored(t *testing.T) {
	server, path := tombstonedServer(t)
	before := server.Journal.Tombstones()
	server.Close()

	reopened, err := OpenServer(server.Store.Root(), "", func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	after := reopened.Journal.Tombstones()
	if len(after) != len(before) || after[path] != before[path] {
		t.Fatalf("the tombstone must survive a restart by replaying frames\nbefore %v\nafter  %v", before, after)
	}
}

// TestCapErrorIsNotADenial keeps the two kinds of refusal apart: a tombstone
// refusal means nothing was authorized and nothing happened, so it must not be
// mistaken for the policy saying no.
func TestCapErrorIsNotADenial(t *testing.T) {
	err := CapError{Code: CodeTombstoned, Message: "x"}
	var denied Denied
	if errors.As(err, &denied) {
		t.Fatal("a tombstone refusal must not read as a policy denial")
	}
	if !errors.Is(err, error(err)) {
		t.Fatal("CapError must satisfy errors.Is against itself")
	}
}
