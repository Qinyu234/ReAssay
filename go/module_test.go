package main

import (
	"os"
	"strings"
	"testing"
)

// TestModuleDigestIsComparable: two runs that reached the same state must report
// the same digest, and a committed change must move it. Without that, "the same
// world" is an opinion and a replay cannot say it reproduced anything.
func TestModuleDigestIsComparable(t *testing.T) {
	files := map[string]string{"a.md": "same\n", "pkg/b.go": "package b\n"}
	first, _ := openTreeServer(t, files)
	second, _ := openTreeServer(t, files)

	before, err := first.World.Digest()
	if err != nil {
		t.Fatal(err)
	}
	twin, err := second.World.Digest()
	if err != nil {
		t.Fatal(err)
	}
	if before == "" {
		t.Fatal("a module with a state must have a digest")
	}
	if before != twin {
		t.Fatalf("equal states must share a digest: %s vs %s", before, twin)
	}

	other, _ := openTreeServer(t, map[string]string{"a.md": "different\n"})
	different, err := other.World.Digest()
	if err != nil {
		t.Fatal(err)
	}
	if different == before {
		t.Fatalf("different states must not share a digest: %s", before)
	}

	grantManifest(t, first, "write@v1")
	if out := runText(t, first, `write a.md "changed\n"`); out.Effect != EffectOK {
		t.Fatalf("write must succeed, got %+v", out)
	}
	after, err := first.World.Digest()
	if err != nil {
		t.Fatal(err)
	}
	if after == before {
		t.Fatal("a committed change must move the digest")
	}
}

// TestDigestCoversKeys: two layouts holding the same bytes are different states.
// A digest over values alone would call them equal and a replay would confirm a
// world that never existed.
func TestDigestCoversKeys(t *testing.T) {
	module := &fsModule{}
	left, err := module.Digest(map[string]string{"a.md": "x\n"})
	if err != nil {
		t.Fatal(err)
	}
	right, err := module.Digest(map[string]string{"b.md": "x\n"})
	if err != nil {
		t.Fatal(err)
	}
	if left == right {
		t.Fatalf("the same bytes under different keys must not share a digest: %s", left)
	}
}

// TestCenterDoesNotKnowTheFilesystem is the point of the module boundary: the
// center records changes and compares digests, and nothing in it may know that a
// key is a path or that undo is built by a capability.
func TestCenterDoesNotKnowTheFilesystem(t *testing.T) {
	for _, name := range []string{"exec.go", "command.go", "world.go"} {
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		text := string(body)
		for _, banned := range []string{"checkWorldPath", "filepath.", "os.", ".Inverse("} {
			if strings.Contains(text, banned) {
				t.Errorf("%s must not know the filesystem, found %q", name, banned)
			}
		}
	}
}

// TestInverseIsInvokedByTheModuleNotTheCenter: the executor sees the inverse
// text in the result. It never holds the function that produced it.
func TestInverseIsInvokedByTheModuleNotTheCenter(t *testing.T) {
	cap, err := CapabilityFor("write")
	if err != nil {
		t.Fatal(err)
	}
	store, err := OpenStore(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	result, err := cap.Exec(Job{
		Request: Request{Target: "a.md", Args: []Arg{{Name: "data", Value: "new\n"}}},
		World:   map[string]string{},
		Store:   store,
	})
	if err != nil {
		t.Fatal(err)
	}
	if result.Backward != "delete_path a.md" {
		t.Fatalf("the capability must report its own inverse, got %q", result.Backward)
	}
}
