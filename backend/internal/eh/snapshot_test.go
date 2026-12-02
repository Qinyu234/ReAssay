package eh

import (
	"errors"
	"strings"
	"testing"
)

func TestFlattenTreeEnumeratesEveryFilePath(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	root := buildSnapshot(t, trees, blobs, map[string]string{
		"README.md":        "root",
		"src/main.go":      "package main",
		"src/a/b/deep.txt": "deep",
		"src/a/c.txt":      "c",
		"foo0":             "zero",
		"foo.txt":          "dot",
	})

	flat, err := FlattenTree(trees, root)
	if err != nil {
		t.Fatalf("FlattenTree: %v", err)
	}
	want := []string{"README.md", "foo.txt", "foo0", "src/a/b/deep.txt", "src/a/c.txt", "src/main.go"}
	got := make([]string, 0, len(flat))
	for p := range flat {
		got = append(got, p)
	}
	got = sortedStrings(got)
	if !equalStrings(got, want) {
		t.Fatalf("paths = %v, want %v", got, want)
	}
	// Each hash must resolve to the exact content that was staged.
	for path, content := range map[string]string{
		"README.md": "root", "src/a/b/deep.txt": "deep", "src/main.go": "package main",
	} {
		raw, err := blobs.ReadBlob(flat[path])
		if err != nil {
			t.Fatalf("ReadBlob(%s): %v", path, err)
		}
		if string(raw) != content {
			t.Fatalf("%s content = %q, want %q", path, raw, content)
		}
	}
}

func TestFlattenTreeFailsClosedOnMissingTree(t *testing.T) {
	trees := newMemTreeStore()
	var missing Hash
	for i := range missing {
		missing[i] = 0xAB
	}
	_, err := FlattenTree(trees, missing)
	if err == nil {
		t.Fatal("want an error for a missing tree")
	}
	if !errors.Is(err, ErrMissingHistory) {
		t.Fatalf("err = %v, want ErrMissingHistory", err)
	}
}

func TestReconstructTreeAndFile(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	root := buildSnapshot(t, trees, blobs, map[string]string{
		"a.txt":     "alpha",
		"dir/b.txt": "beta",
		"dir/sub/c": "gamma",
	})

	t.Run("root listing", func(t *testing.T) {
		entries, err := ReconstructTree(trees, root, "")
		if err != nil {
			t.Fatalf("ReconstructTree: %v", err)
		}
		want := []string{"a.txt", "dir/"}
		got := make([]string, len(entries))
		for i, e := range entries {
			got[i] = e.SortKey()
		}
		if !equalStrings(got, want) {
			t.Fatalf("root entries = %v, want %v", got, want)
		}
	})

	t.Run("nested listing", func(t *testing.T) {
		entries, err := ReconstructTree(trees, root, "dir")
		if err != nil {
			t.Fatalf("ReconstructTree(dir): %v", err)
		}
		want := []string{"b.txt", "sub/"}
		got := make([]string, len(entries))
		for i, e := range entries {
			got[i] = e.SortKey()
		}
		if !equalStrings(got, want) {
			t.Fatalf("dir entries = %v, want %v", got, want)
		}
	})

	t.Run("file content", func(t *testing.T) {
		content, truncated, err := ReconstructFile(blobs, trees, root, "dir/sub/c")
		if err != nil {
			t.Fatalf("ReconstructFile: %v", err)
		}
		if truncated {
			t.Fatal("small file reported truncated")
		}
		if string(content) != "gamma" {
			t.Fatalf("content = %q, want %q", content, "gamma")
		}
	})

	t.Run("missing path", func(t *testing.T) {
		if _, _, err := ReconstructFile(blobs, trees, root, "nope"); !errors.Is(err, ErrPathNotFound) {
			t.Fatalf("err = %v, want ErrPathNotFound", err)
		}
		if _, err := ReconstructTree(trees, root, "nope"); !errors.Is(err, ErrPathNotFound) {
			t.Fatalf("err = %v, want ErrPathNotFound", err)
		}
	})

	t.Run("descending into a file", func(t *testing.T) {
		if _, _, err := ReconstructFile(blobs, trees, root, "a.txt/inner"); !errors.Is(err, ErrNotADirectory) {
			t.Fatalf("err = %v, want ErrNotADirectory", err)
		}
		if _, err := ReconstructTree(trees, root, "a.txt"); !errors.Is(err, ErrNotADirectory) {
			t.Fatalf("err = %v, want ErrNotADirectory", err)
		}
	})

	t.Run("file path that is a directory", func(t *testing.T) {
		if _, _, err := ReconstructFile(blobs, trees, root, "dir"); !errors.Is(err, ErrNotADirectory) {
			t.Fatalf("err = %v, want ErrNotADirectory", err)
		}
	})
}

func TestReconstructFileTruncatesAtTheTwoMiBCap(t *testing.T) {
	trees, blobs := newMemTreeStore(), newMemBlobs()
	big := strings.Repeat("x", MaxReconstructFileBytes+1024)
	root := buildSnapshot(t, trees, blobs, map[string]string{"big.bin": big})

	content, truncated, err := ReconstructFile(blobs, trees, root, "big.bin")
	if err != nil {
		t.Fatalf("ReconstructFile: %v", err)
	}
	if !truncated {
		t.Fatal("oversized file was not reported truncated")
	}
	if len(content) != MaxReconstructFileBytes {
		t.Fatalf("content length = %d, want exactly the cap %d", len(content), MaxReconstructFileBytes)
	}
	if content[0] != 'x' || content[len(content)-1] != 'x' {
		t.Fatal("truncated content is not a prefix of the original")
	}

	// Exactly at the cap must NOT be flagged truncated.
	exact := strings.Repeat("y", MaxReconstructFileBytes)
	root2 := buildSnapshot(t, trees, blobs, map[string]string{"exact.bin": exact})
	content2, truncated2, err := ReconstructFile(blobs, trees, root2, "exact.bin")
	if err != nil {
		t.Fatalf("ReconstructFile(exact): %v", err)
	}
	if truncated2 {
		t.Fatal("a file exactly at the cap was reported truncated")
	}
	if len(content2) != MaxReconstructFileBytes {
		t.Fatalf("exact length = %d, want %d", len(content2), MaxReconstructFileBytes)
	}
}

func TestResolveSnapRef(t *testing.T) {
	rows := []TxLogRow{
		{TxSeq: 1, HlcWallMs: 100, HlcCounter: 0, NewSnapID: "s1"},
		{TxSeq: 2, HlcWallMs: 200, HlcCounter: 1, NewSnapID: "s2"},
	}

	t.Run("by id", func(t *testing.T) {
		got, err := ResolveSnapRef(SnapRef{SnapID: "s2"}, rows)
		if err != nil || got != "s2" {
			t.Fatalf("got %q, %v", got, err)
		}
	})

	t.Run("by hlc", func(t *testing.T) {
		got, err := ResolveSnapRef(SnapRef{Hlc: Hlc{WallMs: 200, Counter: 1}}, rows)
		if err != nil || got != "s2" {
			t.Fatalf("got %q, %v", got, err)
		}
	})

	t.Run("unknown hlc", func(t *testing.T) {
		if _, err := ResolveSnapRef(SnapRef{Hlc: Hlc{WallMs: 999}}, rows); !errors.Is(err, ErrMissingHistory) {
			t.Fatalf("err = %v, want ErrMissingHistory", err)
		}
	})

	t.Run("empty ref", func(t *testing.T) {
		if _, err := ResolveSnapRef(SnapRef{}, rows); !errors.Is(err, ErrMissingHistory) {
			t.Fatalf("err = %v, want ErrMissingHistory", err)
		}
	})

	t.Run("ambiguous hlc names two snapshots", func(t *testing.T) {
		ambiguous := []TxLogRow{
			{TxSeq: 1, HlcWallMs: 100, NewSnapID: "s1"},
			{TxSeq: 2, HlcWallMs: 100, NewSnapID: "s2"},
		}
		_, err := ResolveSnapRef(SnapRef{Hlc: Hlc{WallMs: 100}}, ambiguous)
		if !errors.Is(err, ErrAmbiguousHlc) {
			t.Fatalf("err = %v, want ErrAmbiguousHlc", err)
		}
		if !strings.Contains(err.Error(), "s1") || !strings.Contains(err.Error(), "s2") {
			t.Fatalf("error should name both candidates: %v", err)
		}
	})

	t.Run("repeated hlc naming ONE snapshot is not ambiguous", func(t *testing.T) {
		repeated := []TxLogRow{
			{TxSeq: 1, HlcWallMs: 100, NewSnapID: "s1"},
			{TxSeq: 2, HlcWallMs: 100, NewSnapID: "s1"},
		}
		got, err := ResolveSnapRef(SnapRef{Hlc: Hlc{WallMs: 100}}, repeated)
		if err != nil || got != "s1" {
			t.Fatalf("got %q, %v; want s1", got, err)
		}
	})
}
