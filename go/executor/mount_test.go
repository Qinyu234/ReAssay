package executor

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveMountDefaults(t *testing.T) {
	root := t.TempDir()
	mount, err := resolveMount("", "", root)
	if err != nil {
		t.Fatalf("resolve default mount: %v", err)
	}
	absolute, err := filepath.Abs(root)
	if err != nil {
		t.Fatalf("get absolute path: %v", err)
	}
	if mount.Project != filepath.Base(absolute) {
		t.Fatalf("default project = %q, want %q", mount.Project, filepath.Base(absolute))
	}
	if mount.Owner != defaultOwner() {
		t.Fatalf("default owner = %q, want %q", mount.Owner, defaultOwner())
	}
	if !mount.Valid() {
		t.Fatalf("default mount is invalid: %+v", mount)
	}
}

func TestResolveMountKeepsExplicitNames(t *testing.T) {
	mount, err := resolveMount("alice", "proj", t.TempDir())
	if err != nil {
		t.Fatalf("resolve explicit mount: %v", err)
	}
	if mount.Owner != "alice" || mount.Project != "proj" {
		t.Fatalf("mount = %+v", mount)
	}
}

func TestResolveMountRejectsInvalidNames(t *testing.T) {
	cases := []struct {
		name    string
		owner   string
		project string
	}{
		{name: "owner dot", owner: ".", project: "proj"},
		{name: "owner dot-dot", owner: "..", project: "proj"},
		{name: "owner slash", owner: "a/b", project: "proj"},
		{name: "owner space", owner: "a b", project: "proj"},
		{name: "project colon", owner: "alice", project: "a:b"},
		{name: "project empty", owner: "alice", project: ".."},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := resolveMount(tc.owner, tc.project, t.TempDir()); err == nil {
				t.Fatalf("invalid mount %q/%q was not rejected", tc.owner, tc.project)
			}
		})
	}
}

func TestValidMountName(t *testing.T) {
	for _, name := range []string{"alice", "a-b_c", "A1"} {
		if !validMountName(name) {
			t.Fatalf("%q should be valid", name)
		}
	}
	for _, name := range []string{"", ".", "..", "a/b", "a b", "a.b", "café"} {
		if validMountName(name) {
			t.Fatalf("%q should be invalid", name)
		}
	}
}

func TestOpenRejectsMissingRoot(t *testing.T) {
	if _, err := Open(Config{}); err == nil {
		t.Fatal("Open should fail without root")
	}
}

func TestDefaultOwnerIsValid(t *testing.T) {
	if !validMountName(defaultOwner()) {
		t.Fatalf("default owner %q is invalid", defaultOwner())
	}
}

func TestOpenUsesStateDirectory(t *testing.T) {
	root := t.TempDir()
	if _, err := Open(Config{Root: root}); err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, ".reassay")); err != nil {
		t.Fatalf("state directory was not created: %v", err)
	}
}
