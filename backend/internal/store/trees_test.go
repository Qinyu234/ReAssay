package store

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/reassay/reassay/internal/cas"
	"github.com/reassay/reassay/internal/eh"
)

func TestLoadTreeEntriesAndCASLoader(t *testing.T) {
	ctx := context.Background()
	path, err := ResolveSchemaDoc("")
	if err != nil {
		t.Fatal(err)
	}
	s, err := OpenSQLiteFile(filepath.Join(t.TempDir(), "trees.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	if err := Bootstrap(ctx, s, path); err != nil {
		t.Fatal(err)
	}
	dataDir := t.TempDir()
	bs, err := OpenCASBlobStore(dataDir)
	if err != nil {
		t.Fatal(err)
	}
	content := []byte("hello\nworld\n")
	bh, err := bs.Put(content)
	if err != nil {
		t.Fatal(err)
	}
	tree := cas.Tree{Entries: []cas.Entry{{Name: "a.txt", Kind: cas.KindFile, Hash: bh}}}
	raw, err := tree.EntriesJSON()
	if err != nil {
		t.Fatal(err)
	}
	root := tree.Hash()
	if _, err := s.Exec(ctx,
		`INSERT INTO file_trees (tree_sha256, entries_json) VALUES (?, ?)`,
		root[:], string(raw),
	); err != nil {
		t.Fatal(err)
	}
	entries, err := LoadTreeEntries(ctx, s, eh.Hash(root))
	if err != nil {
		t.Fatalf("LoadTreeEntries: %v", err)
	}
	if len(entries) != 1 || entries[0].Name != "a.txt" || entries[0].Kind != eh.KindFile {
		t.Fatalf("entries = %+v", entries)
	}
	loader := &CASLoader{Q: s, Blobs: bs}
	got, err := loader.ReadBlob(eh.Hash(bh))
	if err != nil {
		t.Fatalf("ReadBlob: %v", err)
	}
	if string(got) != string(content) {
		t.Fatalf("blob = %q, want %q", got, content)
	}
	flat, err := eh.FlattenTree(loader, eh.Hash(root))
	if err != nil {
		t.Fatal(err)
	}
	if flat["a.txt"] != eh.Hash(bh) {
		t.Fatalf("flat = %+v", flat)
	}
}
