package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// openTreeServer opens a server whose world is a real directory tree.
func openTreeServer(t *testing.T, files map[string]string) (*Server, string) {
	t.Helper()
	root := t.TempDir()
	worldDir := filepath.Join(root, "world")
	for key, body := range files {
		path := filepath.Join(worldDir, filepath.FromSlash(key))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	server, err := OpenServer(filepath.Join(root, "state"), worldDir, func() int64 { return 1000 })
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(server.Close)
	return server, worldDir
}

func grantManifest(t *testing.T, server *Server, id string) {
	t.Helper()
	manifest, err := server.Registry.Lookup(id)
	if err != nil {
		t.Fatal(err)
	}
	if err := server.mutate(func() error {
		return server.Journal.Append(Grant{
			V: FormatVersion, Kind: KindGrant,
			GrantID:    "g-" + id,
			User:       "local",
			Capability: capabilityOfManifest(manifest),
			Version:    id,
			Paths:      []string{"**"},
			IssuedBy:   "human:test",
			IssuedAt:   server.Now(),
		})
	}); err != nil {
		t.Fatal(err)
	}
}

func runText(t *testing.T, server *Server, text string) Outcome {
	t.Helper()
	inst, err := server.Admit(text)
	if err != nil {
		t.Fatalf("%q must be legal text: %v", text, err)
	}
	return server.invokeOnActor(Invocation{
		User: "local", Capability: inst.Capability, Manifest: inst.Manifest, Origin: "test",
	}, text, inst.Args, inst.Meta)
}

// TestWriteLandsOnDisk: the directory an operator sees is the world the journal
// projects. A commit that only moved blobs would leave the two silently apart —
// the runtime would be right about its history and useless as an editor.
func TestWriteLandsOnDisk(t *testing.T) {
	server, worldDir := openTreeServer(t, map[string]string{"a.md": "original\n"})
	for _, id := range []string{"write@v1", "delete_path@v1", "restore_path@v1"} {
		grantManifest(t, server, id)
	}

	if out := runText(t, server, `write a.md "changed\n"`); out.Effect != EffectOK {
		t.Fatalf("write must succeed, got %+v", out)
	}
	body, err := os.ReadFile(filepath.Join(worldDir, "a.md"))
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "changed\n" {
		t.Fatalf("the write must land on disk, got %q", body)
	}

	if out := runText(t, server, `write fresh.md "new\n"`); out.Effect != EffectOK {
		t.Fatalf("write of a new file must succeed, got %+v", out)
	}
	if body, err := os.ReadFile(filepath.Join(worldDir, "fresh.md")); err != nil || string(body) != "new\n" {
		t.Fatalf("a new file must appear on disk, got %q / %v", body, err)
	}

	if out := runText(t, server, `delete_path a.md`); out.Effect != EffectOK {
		t.Fatalf("delete must succeed, got %+v", out)
	}
	if _, err := os.Stat(filepath.Join(worldDir, "a.md")); !os.IsNotExist(err) {
		t.Fatalf("delete must remove the file, got %v", err)
	}
}

// TestExternalEditIsNotOverwritten: a runtime that overwrote an edit it never saw
// would be losing the operator's work to protect its own bookkeeping. It refuses
// instead, and says which file moved.
func TestExternalEditIsNotOverwritten(t *testing.T) {
	server, worldDir := openTreeServer(t, map[string]string{"a.md": "original\n"})
	grantManifest(t, server, "write@v1")

	external := filepath.Join(worldDir, "a.md")
	if err := os.WriteFile(external, []byte("edited by hand\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	out := runText(t, server, `write a.md "from the runtime\n"`)
	if out.Effect != EffectFail || out.Code != CodeConflict {
		t.Fatalf("an external edit must be reported as a conflict, got %+v", out)
	}
	body, err := os.ReadFile(external)
	if err != nil {
		t.Fatal(err)
	}
	if string(body) != "edited by hand\n" {
		t.Fatalf("the external edit must survive, got %q", body)
	}
	if world, _ := server.World.Current(); world["a.md"] == "" {
		t.Fatal("the refused write must not move the committed world either")
	}
}

// TestResolveRoots: the flags name a project, not a pile of paths, and an
// ambiguous user/ is an error rather than a guess about whose work to write.
func TestResolveRoots(t *testing.T) {
	base := t.TempDir()
	if _, err := onlyProject(base); err == nil {
		t.Fatal("an empty user directory must not resolve to a project")
	}
	if err := os.Mkdir(filepath.Join(base, "picked"), 0o755); err != nil {
		t.Fatal(err)
	}
	if name, err := onlyProject(base); err != nil || name != "picked" {
		t.Fatalf("one project must resolve to itself, got %q / %v", name, err)
	}
	if err := os.Mkdir(filepath.Join(base, "second"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := onlyProject(base); err == nil {
		t.Fatal("two projects must not resolve without a name")
	}

	world, state, err := resolveRoots("picked", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Base(world) != "picked" {
		t.Fatalf("the project must decide the world root, got %s", world)
	}
	if filepath.Base(state) != "picked" {
		t.Fatalf("the project must decide the state root, got %s", state)
	}

	explicit := filepath.Join(base, "elsewhere")
	world, state, err = resolveRoots("", explicit, "kept")
	if err != nil {
		t.Fatal(err)
	}
	if world != explicit || state != "kept" {
		t.Fatalf("explicit roots must be used as given, got %s / %s", world, state)
	}
}

// TestSnapshotTreeHonoursGitignore: what is not tracked text does not become
// world content. Build output and logs are the bulk of a working tree.
func TestSnapshotTreeHonoursGitignore(t *testing.T) {
	root := t.TempDir()
	files := map[string]string{
		"main.go":             "package main\n",
		"pkg/deep/util.go":    "package deep\n",
		"build/out.bin":       "not really binary\n",
		"debug.log":           "noise\n",
		"keep.log":            "kept\n",
		".hidden/secret.md":   "hidden dir\n",
		".env":                "hidden file\n",
		"pkg/deep/.gitignore": "*.tmp\n",
		"pkg/deep/x.tmp":      "local rule\n",
	}
	for key, body := range files {
		path := filepath.Join(root, filepath.FromSlash(key))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	ignore := "build/\n*.log\n!keep.log\n"
	if err := os.WriteFile(filepath.Join(root, ".gitignore"), []byte(ignore), 0o644); err != nil {
		t.Fatal(err)
	}

	store, err := OpenStore(filepath.Join(t.TempDir(), "state"))
	if err != nil {
		t.Fatal(err)
	}
	world, err := OpenWorld(store, root)
	if err != nil {
		t.Fatal(err)
	}
	snapshot, err := world.Read()
	if err != nil {
		t.Fatal(err)
	}
	keys := sortedKeys(snapshot)
	want := []string{"keep.log", "main.go", "pkg/deep/util.go"}
	if strings.Join(keys, ",") != strings.Join(want, ",") {
		t.Fatalf("snapshot keys\n got %v\nwant %v", keys, want)
	}
}
